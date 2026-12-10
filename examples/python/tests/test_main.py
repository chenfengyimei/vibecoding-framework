"""标准库 unittest，离线可运行：PYTHONPATH=src python -m unittest discover -s tests"""

import unittest

from demo.main import greet


class TestGreet(unittest.TestCase):
    def test_greet(self) -> None:
        self.assertEqual(greet("VCF"), "Hello, VCF!")


if __name__ == "__main__":
    unittest.main()