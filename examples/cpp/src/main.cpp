#include <iostream>
#include <string>

namespace {
std::string greet(const std::string& name) { return "Hello, " + name + "!"; }
}  // namespace

int main() {
  std::cout << greet("VCF") << '\n';
  return 0;
}