#include <iostream>
#include <vector>
using namespace std;

bool is_sorted(vector<int> &a)
{
	for (int i = 0; i + 1 < a.size(); i++)
	{
		if (a[i] > a[i + 1])
		{
			return false;
		}
	}

	return true;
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

	cout << boolalpha << is_sorted(a) << endl;

	return 0;
}
