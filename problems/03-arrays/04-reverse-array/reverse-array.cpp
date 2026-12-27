#include <iostream>
#include <vector>
using namespace std;

void reverse_array_with_new_array(vector<int> &a)
{
	if (a.empty())
		return;

	vector<int> reversed;

	for (int i = a.size() - 1; i >= 0; i--)
	{
		reversed.emplace_back(a[i]);
	}

	a = reversed;
}

void reverse_array_in_place(vector<int> &a)
{
	for (int i = 0; i < int(a.size()) / 2; i++)
	{
		int j = a.size() - 1 - i;

		swap(a[i], a[j]);
	}

	// Or: Do a while loop, with i = 0 and j = end, increment i and decrement j; till i < j
}

int main()
{
	int n;
	cout << ">> ";
	cin >> n;

	vector<int> a(n);
	cout << ">> ";
	for (int &num : a)
	{
		cin >> num;
	}

	reverse_array_with_new_array(a);
	for (int num : a)
	{
		cout << num << " ";
	}
	cout << endl;

	reverse_array_in_place(a);
	for (int num : a)
	{
		cout << num << " ";
	}
	cout << endl;

	return 0;
}
