"""CAS 登录密码加密。

教务 CAS 页面使用 David Shapiro 的 RSAUtils（JavaScript BigInt 实现）做无填充 RSA：
密码先反转，再按 ``chunk_size`` 字节分块、不足补 0，每块以小端序转为整数后做模幂，
结果以 16 位为一组输出十六进制，块之间用空格分隔。

这里用 Python 原生大整数复刻同一算法，因而不再需要 Node.js / execjs。
"""

from __future__ import annotations

_DIGIT_BITS = 16
_DIGIT_HEX = _DIGIT_BITS // 4


def _high_index(n: int) -> int:
    """对应 JS ``biHighIndex``：最高非零 16 位“数字”的下标（0 时为 0）。"""
    return max((n.bit_length() - 1) // _DIGIT_BITS, 0)


def _to_hex(n: int) -> str:
    """对应 JS ``biToHex``：按 16 位一组补零输出十六进制。"""
    width = (_high_index(n) + 1) * _DIGIT_HEX
    return f"{n:0{width}x}"


def rsa_encrypt(modulus_hex: str, exponent_hex: str, plaintext: str) -> str:
    """与 ``RSAUtils.encryptedString(getKeyPair(e, "", m), plaintext)`` 输出一致。"""
    modulus = int(modulus_hex, 16)
    exponent = int(exponent_hex, 16)
    chunk_size = 2 * _high_index(modulus)
    if chunk_size <= 0:
        raise ValueError("RSA 模数过小")

    codes = [ord(ch) for ch in plaintext]
    if any(code > 0xFF for code in codes):
        # 原 JS 实现把两个字节拼进一个 16 位数字，超出 Latin-1 的字符会溢出，服务器同样无法正确解密。
        raise ValueError("密码只能包含 ASCII / Latin-1 字符")
    codes += [0] * (-len(codes) % chunk_size)

    blocks = []
    for start in range(0, len(codes), chunk_size):
        chunk = codes[start : start + chunk_size]
        block = sum((chunk[i] + (chunk[i + 1] << 8)) << (_DIGIT_BITS * (i // 2)) for i in range(0, chunk_size, 2))
        blocks.append(_to_hex(pow(block, exponent, modulus)))
    return " ".join(blocks)


def encrypt_cas_password(modulus_hex: str, exponent_hex: str, password: str) -> str:
    """CAS 页面的 ``get_cas_pwd``：反转密码后加密。"""
    return rsa_encrypt(modulus_hex, exponent_hex, password[::-1])
