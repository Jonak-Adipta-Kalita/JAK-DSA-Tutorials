#include <iostream>
#include <string>
using namespace std;

string sort_by_frequency_bruteforce(string s)
{
	if (s.length() == 0)
		return "";
}

string sort_by_frequency_better(string s)
{
	if (s.length() == 0)
		return "";
}

string sort_by_frequency_optimal(string s)
{
	if (s.length() == 0)
		return "";
}

int main()
{
	string s;
	cout << ">> ";
	cin >> s;

	cout << sort_by_frequency_bruteforce(s) << endl;
	cout << sort_by_frequency_better(s) << endl;
	cout << sort_by_frequency_optimal(s) << endl;

	return 0;
}
