#include <iostream>
#include <vector>
#include <utility>
using namespace std;

int main()
{
    vector<int> data = {64, 34, 25, 12, 22, 11, 90};

    for (int i = 0; i < data.size() - 1; i++)
    {
        bool swapped = false;

        for (int j = 0; j < data.size() - i - 1; j++)
        {
            if (data[j] > data[j + 1])
            {
                swap(data[j], data[j + 1]);
                swapped = true;
            }
        }

        if (!swapped)
        {
            break;
        }
    }

    cout << "sorted: ";

    for (int num : data)
    {
        cout << num << " ";
    }

    return 0;
}