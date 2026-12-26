#include <iostream>
#include <string>
using namespace std;

bool is_palindrome(const string &s, size_t left, size_t right)
{
	if (left >= right)
		return true;

	if (s[left] != s[right])
		return false;

	return is_palindrome(s, left + 1, right - 1);
}

bool is_palindrome(const string &s)
{
	return s.empty() || is_palindrome(s, 0, s.size() - 1);
}

int main()
{
	string s;
	cout << ">> ";
	cin >> s;

	cout << boolalpha << is_palindrome(s) << endl;

	return 0;
}
