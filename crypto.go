package main

import (
	"errors"
	"fmt"
	"math/big"
	"strings"
)

// CAS 登录页使用 David Shapiro 的 RSAUtils（JavaScript BigInt 实现）做无填充 RSA：
// 密码先反转，再按 chunkSize 字节分块、不足补 0，每块以小端序转为整数后做模幂，
// 结果按 16 位一组输出十六进制，块之间用空格分隔。这里用 math/big 复刻同一算法。

const digitBits = 16

// highIndex 对应 JS biHighIndex：最高非零 16 位“数字”的下标（0 时为 0）。
func highIndex(n *big.Int) int {
	if n.BitLen() == 0 {
		return 0
	}
	return (n.BitLen() - 1) / digitBits
}

// toHex 对应 JS biToHex：按 16 位一组补零输出。
func toHex(n *big.Int) string {
	s := n.Text(16)
	width := (highIndex(n) + 1) * digitBits / 4
	if len(s) < width {
		s = strings.Repeat("0", width-len(s)) + s
	}
	return s
}

// rsaEncrypt 与 RSAUtils.encryptedString(getKeyPair(e, "", m), plaintext) 输出一致。
func rsaEncrypt(modulusHex, exponentHex, plaintext string) (string, error) {
	modulus, ok1 := new(big.Int).SetString(modulusHex, 16)
	exponent, ok2 := new(big.Int).SetString(exponentHex, 16)
	if !ok1 || !ok2 {
		return "", errors.New("RSA 公钥格式错误")
	}
	chunkSize := 2 * highIndex(modulus)
	if chunkSize <= 0 {
		return "", errors.New("RSA 模数过小")
	}

	var codes []int
	for _, r := range plaintext {
		// 原 JS 实现把两个字节拼进一个 16 位数字，超出 Latin-1 的字符会溢出，服务器同样无法正确解密。
		if r > 0xFF {
			return "", errors.New("密码只能包含 ASCII / Latin-1 字符")
		}
		codes = append(codes, int(r))
	}
	for len(codes)%chunkSize != 0 {
		codes = append(codes, 0)
	}

	var blocks []string
	for start := 0; start < len(codes); start += chunkSize {
		block := new(big.Int)
		for i := chunkSize - 2; i >= 0; i -= 2 {
			digit := codes[start+i] + codes[start+i+1]<<8
			block.Lsh(block, digitBits)
			block.Add(block, big.NewInt(int64(digit)))
		}
		blocks = append(blocks, toHex(new(big.Int).Exp(block, exponent, modulus)))
	}
	return strings.Join(blocks, " "), nil
}

// encryptCASPassword CAS 页面的 get_cas_pwd：反转密码后加密。
func encryptCASPassword(modulusHex, exponentHex, password string) (string, error) {
	r := []rune(password)
	for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {
		r[i], r[j] = r[j], r[i]
	}
	s, err := rsaEncrypt(modulusHex, exponentHex, string(r))
	if err != nil {
		return "", fmt.Errorf("密码加密失败：%w", err)
	}
	return s, nil
}
