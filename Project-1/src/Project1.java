import java.util.ArrayList;
import java.util.Arrays;
import java.util.HashMap;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;
import java.util.Scanner;
import java.util.Collections;

public class Project1 {

    public static void main(String[] args) {
        Scanner scanner = new Scanner(System.in);
        List<Integer> numbers = new ArrayList<>();

        // Read an arbitrary number of integers from standard input
        while (scanner.hasNextInt()) {
            numbers.add(scanner.nextInt());
        }
        scanner.close();

        if (numbers.isEmpty()) {
            System.out.println("No numbers provided.");
            return;
        }

        // 1. Number of elements (numbers)
        System.out.println("1. Number of elements: " + countElements(numbers));

        // 2. Number of different numbers
        System.out.println("2. Number of different numbers: " + countDifferentNumbers(numbers));

        // 3. Number of even numbers
        System.out.println("3. Number of even numbers: " + countEvenNumbers(numbers));

        // 4. Number of odd numbers
        System.out.println("4. Number of odd numbers: " + countOddNumbers(numbers));

        // 5. Frequency of repetition for each number (in percentage)
        System.out.println("5. Frequency of repetition for each number:");
        printFrequencies(numbers);

        // 6. The number with the maximum occurrence
        System.out.println("6. Number with maximum occurrence: " + numberMaxOccurrence(numbers));

        // 7. Largest number
        System.out.println("7. Largest number: " + largestNumber(numbers));

        // 8. Second smallest number
        try {
            System.out.println("8. Second smallest number: " + secondSmallestNumber(numbers));
        } catch (IllegalArgumentException e) {
            System.out.println("8. Second smallest number: " + e.getMessage());
        }

        // 9. The average of all numbers
        System.out.printf("9. Average of all numbers: %.4f%n", average(numbers));

        // 10. Standard deviation
        System.out.printf("10. Standard deviation: %.4f%n", standardDeviation(numbers));

        // 11. Median
        System.out.println("11. Median: " + median(numbers));

        // 12. Sum of all numbers (safe from integer overflow)
        System.out.println("12. Sum of all numbers: " + sumOfNumbers(numbers));

        // 13. Count the number of palindromic number numbers
        System.out.println("13. Number of palindromic numbers: " + countPalindromicNumbers(numbers));

        // 14. Largest palindromic number, that is smaller than the greatest number in the list
        Integer maxPal = largestPalindromicSmallerThanMax(numbers);
        if (maxPal != null) {
            System.out.println("14. Largest palindromic number smaller than greatest: " + maxPal);
        } else {
            System.out.println("14. Largest palindromic number smaller than greatest: None");
        }

        // 15. Numbers in reversed order delimited by a comma
        System.out.print("15. Reversed order: ");
        printReversed(numbers);
    }

    // Task 1: Count total number of elements
    public static int countElements(List<Integer> list) {
        return list.size();
    }

    // Task 2: Count distinct values
    public static int countDifferentNumbers(List<Integer> list) {
        Map<Integer, Boolean> seen = new HashMap<>();
        for (int num : list) {
            seen.put(num, true);
        }
        return seen.size();
    }

    // Task 3: Count even numbers
    public static int countEvenNumbers(List<Integer> list) {
        int count = 0;
        for (int num : list) {
            if (num % 2 == 0) {
                count++;
            }
        }
        return count;
    }

    // Task 4: Count odd numbers
    public static int countOddNumbers(List<Integer> list) {
        int count = 0;
        for (int num : list) {
            if (num % 2 != 0) {
                count++;
            }
        }
        return count;
    }

    // Task 5: Print occurrence percentage of each number
    public static void printFrequencies(List<Integer> list) {
        Map<Integer, Integer> freq = new LinkedHashMap<>();
        for (int num : list) {
            freq.put(num, freq.getOrDefault(num, 0) + 1);
        }
        double total = list.size();
        for (Map.Entry<Integer, Integer> entry : freq.entrySet()) {
            double percentage = (entry.getValue() * 100.0) / total;
            System.out.printf("   Number %d: %.2f%%%n", entry.getKey(), percentage);
        }
    }

    // Task 6: Find the number with the maximum occurrences
    public static int numberMaxOccurrence(List<Integer> list) {
        Map<Integer, Integer> freq = new HashMap<>();
        for (int num : list) {
            freq.put(num, freq.getOrDefault(num, 0) + 1);
        }
        int maxCount = -1;
        int mostFrequent = list.get(0);
        for (Map.Entry<Integer, Integer> entry : freq.entrySet()) {
            if (entry.getValue() > maxCount) {
                maxCount = entry.getValue();
                mostFrequent = entry.getKey();
            }
        }
        return mostFrequent;
    }

    // Task 7: Find the maximum value
    public static int largestNumber(List<Integer> list) {
        int max = list.get(0);
        for (int num : list) {
            if (num > max) {
                max = num;
            }
        }
        return max;
    }

    // Task 8: Find the second smallest number
    public static int secondSmallestNumber(List<Integer> list) {
        if (list.size() < 2) {
            throw new IllegalArgumentException("List contains less than 2 elements");
        }
        int[] arr = new int[list.size()];
        for (int i = 0; i < list.size(); i++) {
            arr[i] = list.get(i);
        }
        Arrays.sort(arr);
        int smallest = arr[0];
        for (int i = 1; i < arr.length; i++) {
            if (arr[i] > smallest) {
                return arr[i];
            }
        }
        throw new IllegalArgumentException("No distinct second smallest number found");
    }

    // Task 9: Calculate average (using long accumulator to prevent overflow)
    public static double average(List<Integer> list) {
        long sum = 0;
        for (int num : list) {
            sum += num;
        }
        return (double) sum / list.size();
    }

    // Task 10: Calculate standard deviation
    public static double standardDeviation(List<Integer> list) {
        double avg = average(list);
        double varianceSum = 0;
        for (int num : list) {
            varianceSum += Math.pow(num - avg, 2);
        }
        return Math.sqrt(varianceSum / list.size());
    }

    /**
     * Calculates the median of the given list of integers.
     *
     * @pre list != null && !list.isEmpty()
     *      Precondition: The input list must not be null and must contain at least one integer.
     * @post \result represents the middle element of the sorted list when the size is odd,
     *       or the arithmetic mean of the two middle elements when the size is even.
     *       Postcondition: Returns the accurate mathematical median as a double.
     * @param list the list of integers to calculate the median from
     * @return the calculated median value
     * @throws IllegalArgumentException if list is null or empty
     */
    public static double median(List<Integer> list) {
        if (list == null || list.isEmpty()) {
            throw new IllegalArgumentException("List cannot be null or empty");
        }
        List<Integer> sorted = new ArrayList<>(list);
        Collections.sort(sorted);
        int n = sorted.size();
        if (n % 2 != 0) {
            return sorted.get(n / 2);
        } else {
            long middleSum = (long) sorted.get(n / 2 - 1) + sorted.get(n / 2);
            return middleSum / 2.0;
        }
    }

    // Task 12: Sum of all numbers (using long to handle integer overflow)
    public static long sumOfNumbers(List<Integer> list) {
        long total = 0;
        for (int num : list) {
            total += num;
        }
        return total;
    }

    // Helper method: check if a number is a palindrome
    public static boolean isPalindrome(int number) {
        if (number < 0) {
            return false;
        }
        String s = Integer.toString(number);
        int left = 0;
        int right = s.length() - 1;
        while (left < right) {
            if (s.charAt(left) != s.charAt(right)) {
                return false;
            }
            left++;
            right--;
        }
        return true;
    }

    // Task 13: Count palindromic numbers
    public static int countPalindromicNumbers(List<Integer> list) {
        int count = 0;
        for (int num : list) {
            if (isPalindrome(num)) {
                count++;
            }
        }
        return count;
    }

    /**
     * Finds the largest palindromic number strictly smaller than the maximum value in the list.
     *
     * @pre list != null && !list.isEmpty()
     *      Precondition: The input list must not be null and must contain at least one integer.
     * @post (\result == null && (\forall int x : list; !isPalindrome(x) || x >= largestNumber(list))) ||
     *       (\result != null && isPalindrome(\result) && \result < largestNumber(list) &&
     *       (\forall int x : list; (isPalindrome(x) && x < largestNumber(list)) ==> \result >= x))
     *      Postcondition: Returns the maximum palindrome strictly smaller than the largest value in the list,
     *      or null if no such palindrome exists.
     * @param list the list of integers to analyze
     * @return the largest palindrome smaller than max, or null if absent
     * @throws IllegalArgumentException if list is null or empty
     */
    public static Integer largestPalindromicSmallerThanMax(List<Integer> list) {
        if (list == null || list.isEmpty()) {
            throw new IllegalArgumentException("List cannot be null or empty");
        }
        int max = largestNumber(list);
        Integer bestPalindrome = null;
        for (int num : list) {
            if (num < max && isPalindrome(num)) {
                if (bestPalindrome == null || num > bestPalindrome) {
                    bestPalindrome = num;
                }
            }
        }
        return bestPalindrome;
    }

    // Task 15: Print received numbers in reversed order delimited by a comma
    public static void printReversed(List<Integer> list) {
        for (int i = list.size() - 1; i >= 0; i--) {
            System.out.print(list.get(i));
            if (i > 0) {
                System.out.print(", ");
            }
        }
        System.out.println();
    }
}