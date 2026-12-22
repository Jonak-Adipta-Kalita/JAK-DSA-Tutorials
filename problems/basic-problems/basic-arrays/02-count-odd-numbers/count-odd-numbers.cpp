#include <iostream>
#include <vector>
using namespace std;

int count_odd(vector<int> &a)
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

	cout << count_odd(a) << endl;

	return 0;
}
