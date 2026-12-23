#include <iostream>
#include <vector>
using namespace std;

vector<int> reverse_array(vector<int> &a)
{
	// TODO
	return {};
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

	for (int num : reverse_array(a))
	{
		cout << num << " ";
	}
	cout << endl;

	return 0;
}
