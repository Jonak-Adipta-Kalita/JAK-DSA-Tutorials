#include <iostream>
using namespace std;

int main()
{
	int n;
	cout << ">> ";
	cin >> n;

	for (int i = 0; i < n; i++)
	{
		string stars, spaces;

		for (int j = 0; j < i + 1; j++)
		{
			stars += '*';
		}

		for (int j = 0; j < 2 * (n - i - 1); j++)
		{
			spaces += ' ';
		}

		cout << stars << spaces << stars << endl;
	}

	for (int i = 1; i < n; i++)
	{
		string stars, spaces;

		for (int j = 0; j < n - i; j++)
		{
			stars += '*';
		}

		for (int j = 0; j < 2 * i; j++)
		{
			spaces += ' ';
		}

		cout << stars << spaces << stars << endl;
	}

	return 0;
}
