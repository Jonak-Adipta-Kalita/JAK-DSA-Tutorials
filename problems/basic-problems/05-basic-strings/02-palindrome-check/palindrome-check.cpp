#include <iostream>
#include <string>
using namespace std;

bool is_palindrome(string s)
{
	int left = 0;
	int right = s.size() - 1;

	while (left < right)
	{
		if (s[left] != s[right])
			return false;

		left++;
		right--;
	}

	return true;
}

int main()
{
	string s;
	cout << ">> ";
	cin >> s;

	cout << boolalpha << is_palindrome(s) << endl;

	return 0;
}
