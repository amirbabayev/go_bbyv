public class Types {

    public static void main(String[] args) {
        overview();
        overflow();
    }

    public static void overview() {
        int grade = 6;
        System.out.println("Grade is " + grade);

        grade = 9;
        System.out.println("Grade is " + grade);

        grade = grade - 2;
        System.out.println("Grade is " + grade);

        long points = 50L;
        System.out.println("Points: " + points);
    }

    public static void overflow() {
        int min = Integer.MIN_VALUE;
        int max = Integer.MAX_VALUE;

        System.out.println("Min: " + min);
        System.out.println("Max: " + max);

        System.out.println("Max + 1 is " + (max + 1));
        System.out.println("Min - 1 is " + (min - 1));

        long maxL = Long.MAX_VALUE;
        System.out.println("Max long value is " + maxL);
        System.out.println("Long Max + 1 is " + (maxL + 1));
    }
}