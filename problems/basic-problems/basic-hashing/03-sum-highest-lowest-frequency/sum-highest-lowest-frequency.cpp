#include <iostream>
#include <vector>
using namespace std;

int sum_highest_lowest_frequency(vector<int> &a)
{
	// TODO
	return 0;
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

	cout << sum_highest_lowest_frequency(a) << endl;

	return 0;
}
