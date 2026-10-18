public class Operators {

    public static void main(String[] args) {
        basicOperators();
        nums();
    }

    public static void basicOperators() {
        double a = 7;
        double b = 3;

        System.out.println("a is: " + a);
        System.out.println("b is: " + b);

        System.out.println("a + b is: " + (a + b));
        System.out.println("a - b is: " + (a - b));
        System.out.println("a * b is: " + (a * b));
        System.out.println("a / b is: " + (a / b));
        System.out.println("a % b is: " + (a % b));

        int c = 1;
        c++;
        c+=2;
        System.out.println("c is: " + c);
        c--;
        --c;
        c*=5;
        System.out.println("c is: " + c);

        int x = 1;
        System.out.println( x );
        System.out.println( x++ );
        System.out.println( x );
        System.out.println( ++x );
    }

    public static void nums() {
        int a = 8, b = 5;

        int c = a + b;
        System.out.println(c);

        c = Math.max(a, b);
        System.out.println(c);
        
        c = Math.min(a, b);
        System.out.println(c);

        c = (int) Math.pow(a, b);
        System.out.println( c );

        System.out.println( 2.7f );
        System.out.println( (int) 2.7f );
        System.out.println( Math.round(2.7f) );
        System.out.println( Math.round(2.4f) );
        System.out.println( Math.floor(2.4f) );
        System.out.println( Math.ceil(2.4f) );

        System.out.println("RANDOM");
        System.out.println( Math.random() );
        System.out.println( Math.random() );
        System.out.println( Math.random() );
        System.out.println( Math.random() );
        System.out.println( Math.random() );
//[-3, 7)
        System.out.println( (int) Math.random() *10 - 3 );
        System.out.println( (int) Math.random() *10 - 3 );
        System.out.println( (int) Math.random() *10 - 3 );
        System.out.println( (int) Math.random() *10 - 3 );
    }
}