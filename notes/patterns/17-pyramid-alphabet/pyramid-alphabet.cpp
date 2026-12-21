#include <iostream>
using namespace std;

int main()
{
	int n;
	cout << ">> ";
	cin >> n;

	for (int i = 0; i < n; i++)
	{
		string spaces, alphabets, rev_alphabets;

		for (int j = 0; j < n - i - 1; j++)
		{
			spaces += " ";
		}

		cout << spaces;

		char ch = 'A';
		int breakpoint = (2 * i + 1) / 2;
		for (int j = 0; j < 2 * i + 1; j++)
		{
			cout << ch;
			if (j <= breakpoint)
				ch++;
			else
				ch--;
		}

		cout << spaces << endl;
	}

	return 0;
}
