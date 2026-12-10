"""最小入口： greet 返回问候语。"""


def greet(name: str) -> str:
    return f"Hello, {name}!"


if __name__ == "__main__":
    print(greet("VCF"))