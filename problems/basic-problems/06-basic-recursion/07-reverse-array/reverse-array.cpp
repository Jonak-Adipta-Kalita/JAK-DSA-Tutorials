#include <iostream>
#include <vector>
using namespace std;

void reverse_array(vector<int> &a, size_t left, size_t right)
{
	if (left >= right)
		return;

	swap(a[left], a[right]);

	reverse_array(a, left + 1, right - 1);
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

	if (n > 0)
		reverse_array(a, 0, n - 1);

	for (int num : a)
	{
		cout << num << " ";
	}
	cout << endl;

	return 0;
}
