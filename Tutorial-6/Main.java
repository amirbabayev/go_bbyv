public class Main {

    public static void main(String[] args) {
        String[] strArr = new String[10];
        System.out.println("Last legal index: " + (strArr.length - 1));

        int[] arr1 = {1, 4, 2, -5, 0, -6, 17, 213, 8};

        ArraysHelper.printIntArray(arr1, true);
        ArraysHelper.printIntArray(arr1, false);

        System.out.println("SUM: " + ArraysHelper.sumIntArray(arr1));
        System.out.println("Average: " + ArraysHelper.averageOfIntArray(arr1));
        System.out.println("MAX ELEMENT: " + ArraysHelper.findMaxInIntArray(arr1));
        System.out.println("Number of even elements: " + ArraysHelper.countEven(arr1));

        int[] a = {1, 2, 3};
        int[] b = {1, 2, 3};

        System.out.println("Are a and b equal? " + ArraysHelper.checkIfEqual(a, b));
        System.out.println("Are a and arr1 equal? " + ArraysHelper.checkIfEqual(a, arr1));

        System.out.println("Is 0 in arr1: " + ArraysHelper.searchForELt(arr1, 0));
        System.out.println("Is 5432 in arr1: " + ArraysHelper.searchForELt(arr1, 5432));

        int[] reversed = ArraysHelper.reverseIntArray(arr1);
        ArraysHelper.printIntArray(reversed, true);

        System.out.println("ORIGINAL ARRAY:");
        ArraysHelper.printIntArray(arr1, true);
    }
}