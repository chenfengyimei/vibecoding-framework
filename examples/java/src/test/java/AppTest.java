// 无第三方测试框架依赖：以 main 方法自检，java 直接运行即可。
public class AppTest {

    public static void main(String[] args) {
        String actual = App.greet("VCF");
        if (!"Hello, VCF!".equals(actual)) {
            throw new AssertionError("greet() = " + actual);
        }
        System.out.println("AppTest ok");
    }
}