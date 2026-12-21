import java.util.Arrays;

public class BubbleSort {
    public static void main(String[] args) {
        int[] a = { 54, 23, 32, 45, 8, 4, 54, 5 };

        for (int i = 0; i < a.length; i++) {
            boolean toSwap = false;

            for (int j = 0; j < a.length - i - 1; j++) {
                if (a[j] > a[j + 1]) {
                    int temp = a[j];
                    a[j] = a[j + 1];
                    a[j + 1] = temp;

                    toSwap = true;
                }
            }

            if (!toSwap) {
                break;
            }
        }

        System.out.println("sorted: " + Arrays.toString(a));
    }
}
