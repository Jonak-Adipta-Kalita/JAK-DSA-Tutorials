#include <iostream>
#include <vector>
using namespace std;

int sum_array(vector<int> &a, int lastIndex)
{
	if (lastIndex < 0)
		return 0;

	return a[lastIndex] +
		   sum_array(a, lastIndex - 1);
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

	cout << sum_array(a, a.size() - 1) << endl;

	return 0;
}
