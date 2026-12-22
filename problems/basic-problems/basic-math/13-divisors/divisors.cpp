#include <iostream>
#include <vector>
using namespace std;

vector<int> divisors(int n)
{
	// TODO
	return {};
}

int main()
{
	int n;
	cout << ">> ";
	cin >> n;

	for (int num : divisors(n))
	{
		cout << num << " ";
	}
	cout << endl;

	return 0;
}
