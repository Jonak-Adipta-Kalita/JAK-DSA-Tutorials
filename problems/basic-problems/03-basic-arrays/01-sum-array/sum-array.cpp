#include <iostream>
#include <vector>
using namespace std;

int sum_array(vector<int> &a)
{
	int sum = 0;

	for (int &num : a)
	{
		sum += num;
	}

	return sum;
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

	cout << sum_array(a) << endl;

	return 0;
}
