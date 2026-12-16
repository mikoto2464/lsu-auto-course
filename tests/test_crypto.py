import json
import random
import shutil
import subprocess
import textwrap

import pytest

from lsu_course.crypto import encrypt_cas_password

MODULUS = (
    "a3f57bc392e6edc392b9ec9f3d79337b339ab4626e265de042e2139235e5f4f21397be9176d98c60824cb3a344d989904b15"
    "15bdb263ed3a6f2529cd61d819620bc7b6c6478f49b742c3f19ecada32d32b48717418cb61555e460746acf4c5658cf92d0b"
    "e376ba296bfbd07bb8227c4cb29cafe023d864099dedfe04f1a5d927"
)
EXPONENT = "10001"


def test_known_vector():
    # 由原 security.js（tests/fixtures）对同一公钥计算得出
    expected = (
        "2c67a1a62e8caa8a874d40482c43fabc9d7bc4f6ae781a5242f9f9a6501b065343832800a5f6326d18fcda80824318be"
        "5810f3e2c96c70e4d1d4704f9387e498a59ffd5f6a0150b76699ed7babf6e686d7e4ab063ea3a034ce612ae490d8e5641c"
        "2b1458b8b415eeee2a564a170b97169e319a3b61994b5616d258e99501f4e9"
    )
    assert encrypt_cas_password(MODULUS, EXPONENT, "Passw0rd!") == expected


def test_rejects_wide_characters():
    with pytest.raises(ValueError, match="ASCII"):
        encrypt_cas_password(MODULUS, EXPONENT, "密码")


@pytest.mark.skipif(shutil.which("node") is None, reason="需要 Node.js")
def test_matches_original_javascript(fixtures, tmp_path):
    rng = random.Random(2464)
    passwords = ["", "a", "Passw0rd!", "x" * 130, "\xe9\xff"]
    passwords += ["".join(chr(rng.randint(33, 126)) for _ in range(rng.randint(1, 80))) for _ in range(20)]

    runner = tmp_path / "runner.js"
    runner.write_text(
        textwrap.dedent(
            """
            const fs = require("fs"), vm = require("vm");
            const ctx = {}; vm.createContext(ctx);
            vm.runInContext(fs.readFileSync(process.argv[2], "utf8").replace(/^\\uFEFF/, ""), ctx);
            const [m, e, pws] = JSON.parse(fs.readFileSync(0, "utf8"));
            console.log(JSON.stringify(pws.map((p) => ctx.get_cas_pwd(m, e, p))));
            """
        ),
        encoding="utf-8",
    )
    out = subprocess.run(
        ["node", str(runner), str(fixtures / "security.js")],
        input=json.dumps([MODULUS, EXPONENT, passwords]),
        capture_output=True,
        text=True,
        check=True,
    ).stdout
    assert json.loads(out) == [encrypt_cas_password(MODULUS, EXPONENT, p) for p in passwords]
