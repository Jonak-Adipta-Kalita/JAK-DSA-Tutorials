#include <iostream>
#include <vector>
using namespace std;

int sum_array(vector<int> &a, int last_index)
{
	if (last_index < 0)
		return 0;

	return a[last_index] +
		   sum_array(a, last_index - 1);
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
