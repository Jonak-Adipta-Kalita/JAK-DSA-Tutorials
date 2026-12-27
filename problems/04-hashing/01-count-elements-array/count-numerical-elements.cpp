#include <bits/stdc++.h>
using namespace std;

void use_hash_array()
{
    int n;
    cout << "How many Elements in Array >> ";
    cin >> n;

    int arr[n];
    cout << "The Array >> ";
    for (int i = 0; i < n; i++)
    {
        cin >> arr[i];
    }

    // precompute
    int min_value = 0, max_value = 0;
    if (n > 0)
    {
        min_value = *min_element(arr, arr + n);
        max_value = *max_element(arr, arr + n);
    }

    vector<int> hash_array(max_value - min_value + 1, 0);
    for (int i = 0; i < n; i++)
    {
        hash_array[arr[i] - min_value]++;
    }

    int q;
    cout << "How many count fetches >> ";
    cin >> q;

    while (q--)
    {
        int number;
        cout << "Fetch count of >> ";
        cin >> number;

        if (number < min_value || number > max_value)
            cout << 0 << endl;
        else
            cout << hash_array[number - min_value] << endl;
    }
}

void use_hash_map()
{
    int n;
    cout << "How many Elements in Array >> ";
    cin >> n;

    int arr[n];
    cout << "The Array >> ";
    for (int i = 0; i < n; i++)
    {
        cin >> arr[i];
    }

    // precompute
    unordered_map<int, int> hash_map;
    for (int i = 0; i < n; i++)
    {
        hash_map[arr[i]]++;
    }

    int q;
    cout << "How many count fetches >> ";
    cin >> q;

    while (q--)
    {
        int number;
        cout << "Fetch count of >> ";
        cin >> number;

        cout << hash_map[number] << endl;
    }
}

int main()
{
    // use_hash_array();
    use_hash_map();

    return 0;
}