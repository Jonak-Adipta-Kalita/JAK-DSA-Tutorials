#include <iostream>
using namespace std;

int main()
{
	int n;
	cout << ">> ";
	cin >> n;

	for (int i = 0; i <= n; i++)
	{
		for (char ch = 'A' + (n - i); ch <= 'A' + n; ch++)
		{
			cout << ch;
		}

		cout << endl;
	}

	return 0;
}
