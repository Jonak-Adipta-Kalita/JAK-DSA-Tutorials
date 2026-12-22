#include <iostream>
#include <vector>
using namespace std;

bool is_sorted(vector<int> &a)
{
	// TODO
	return false;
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
