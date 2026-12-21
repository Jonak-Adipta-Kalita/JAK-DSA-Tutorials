import java.util.Arrays;

public class SelectionSort {
    public static void main(String[] args) {
        int[] a = { 54, 23, 32, 45, 8, 4, 54, 5 };

        for (int i = 0; i < a.length - 1; i++) {
            int smallest_i = i;

            for (int j = i + 1; j < a.length; j++) {
                if (a[j] < a[smallest_i]) {
                    smallest_i = j;
                }
            }

            int temp = a[smallest_i];
            a[smallest_i] = a[i];
            a[i] = temp;
        }

        System.out.println("sorted: " + Arrays.toString(a));
    }
}
