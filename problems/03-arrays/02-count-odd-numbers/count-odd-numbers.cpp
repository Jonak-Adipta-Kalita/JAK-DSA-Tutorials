#include <iostream>
#include <vector>
using namespace std;

int count_odd(vector<int> &a)
{
	int count = 0;

	for (int num : a)
	{
		if (num % 2 != 0)
		{
			count++;
		}
	}

	return count;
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

	cout << count_odd(a) << endl;

	return 0;
}
