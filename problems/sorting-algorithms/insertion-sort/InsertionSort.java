import java.util.Arrays;

public class InsertionSort {
    public static void main(String[] args) {
        int[] a = { 54, 23, 32, 45, 8, 4, 54, 5 };

        for (int i = 1; i < a.length; i++) {
            int key = a[i];
            int j = i - 1;

            while (j >= 0 && a[j] > key) {
                a[j + 1] = a[j];
                j -= 1;
            }

            a[j + 1] = key;
        }

        System.out.println("sorted: " + Arrays.toString(a));
    }
}
