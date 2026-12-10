cmake_minimum_required(VERSION 3.16)
project(vcf_cpp_demo LANGUAGES CXX)

set(CMAKE_CXX_STANDARD 17)
set(CMAKE_CXX_STANDARD_REQUIRED ON)

add_executable(vcf_cpp_demo src/main.cpp)

# 零第三方依赖：ctest 直接运行可执行文件，不引入 googletest/catch2。
enable_testing()
add_test(NAME greet COMMAND vcf_cpp_demo)