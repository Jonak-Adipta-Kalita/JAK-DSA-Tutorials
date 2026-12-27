#include <bits/stdc++.h>
using namespace std;

void use_hash_array()
{
    int n;
    cout << "How many Elements in Array >> ";
    cin >> n;

    char arr[n];
    cout << "The Array >> ";
    for (int i = 0; i < n; i++)
    {
        cin >> arr[i];
    }

    // precompute
    int hash_array[256] = {0};
    for (int i = 0; i < n; i++)
    {
        hash_array[(unsigned char)arr[i]]++;
    }

    int q;
    cout << "How many count fetches >> ";
    cin >> q;

    while (q--)
    {
        char ch;
        cout << "Fetch count of >> ";
        cin >> ch;

        cout << hash_array[(unsigned char)ch] << endl;
    }
}

void use_hash_map()
{
    int n;
    cout << "How many Elements in Array >> ";
    cin >> n;

    char arr[n];
    cout << "The Array >> ";
    for (int i = 0; i < n; i++)
    {
        cin >> arr[i];
    }

    // precompute
    unordered_map<char, int> hash_map;
    for (int i = 0; i < n; i++)
    {
        hash_map[arr[i]]++;
    }

    int q;
    cout << "How many count fetches >> ";
    cin >> q;

    while (q--)
    {
        char ch;
        cout << "Fetch count of >> ";
        cin >> ch;

        cout << hash_map[ch] << endl;
    }
}

int main()
{
    // use_hash_array();
    use_hash_map();

    return 0;
}