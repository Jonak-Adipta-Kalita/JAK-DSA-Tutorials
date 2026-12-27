#include <iostream>
#include <string>
using namespace std;

string largest_odd_number(string s)
{
	int i = 0;
	int j = s.size() - 1;

	for (; j >= 0; j--)
	{
		if (int(s[j] - '0') % 2 != 0)
			break;
	}

	for (; i <= j; i++)
	{
		if (int(s[i] != '0'))
			break;
	}

	return s.substr(i, j - i + 1);
}

int main()
{
	string s;
	cout << ">> ";
	cin >> s;

	cout << largest_odd_number(s) << endl;

	return 0;
}
