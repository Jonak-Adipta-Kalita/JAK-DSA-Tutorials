#include <iostream>
#include <vector>
using namespace std;

int second_highest_occurring(vector<int> &a)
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

	cout << second_highest_occurring(a) << endl;

	return 0;
}
