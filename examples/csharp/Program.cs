namespace VcfDemo;

internal static class Program
{
    internal static string Greet(string name) => $"Hello, {name}!";

    private static void Main() => Console.WriteLine(Greet("VCF"));
}