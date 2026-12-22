#include <iostream>
#include <string>
using namespace std;

bool is_palindrome(string s)
{
	// TODO
	return false;
}

int main()
{
	string s;
	cout << ">> ";
	cin >> s;

	cout << boolalpha << is_palindrome(s) << endl;

	return 0;
}
