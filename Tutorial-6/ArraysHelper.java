public class ArraysHelper {

    public static void printIntArray(int[] arr, boolean fromStart) {
        if (fromStart) {
            System.out.print("From start: ");
            for (int i = 0; i < arr.length; i++) {
                System.out.print(arr[i] + " ");
            }
            System.out.println();
        } else {
            System.out.print("Printed backwards: ");
            for (int i = arr.length - 1; i >= 0; i--) {
                System.out.print(arr[i] + " ");
            }
            System.out.println();
        }
    }

    public static int sumIntArray(int[] arr) {
        int sum = 0;
        for (int element : arr) {
            sum += element;
        }
        return sum;
    }

    public static double averageOfIntArray(int[] arr) {
        if (arr.length == 0) return 0.0;
        int sum = sumIntArray(arr);
        return (double) sum / arr.length;
    }

    public static int findMaxInIntArray(int[] arr) {
        int max = arr[0];
        for (int element : arr) {
            if (element > max) {
                max = element;
            }
        }
        return max;
    }

    public static int countEven(int[] arr) {
        int count = 0;
        for (int element : arr) {
            if (element % 2 == 0) {
                count++;
            }
        }
        return count;
    }

    public static boolean checkIfEqual(int[] a, int[] b) {
        if (a.length != b.length) {
            return false;
        }
        for (int i = 0; i < a.length; i++) {
            if (a[i] != b[i]) {
                return false;
            }
        }
        return true;
    }

    public static boolean searchForELt(int[] arr, int target) {
        for (int elt : arr) {
            if (elt == target) {
                return true;
            }
        }
        return false;
    }

    public static int[] reverseIntArray(int[] arr) {
        int[] reversedArr = new int[arr.length];
        for (int i = 0; i < arr.length; i++) {
            reversedArr[i] = arr[arr.length - 1 - i];
        }
        return reversedArr;
    }
}