#include <bits/stdc++.h>
using namespace std;

bool is_palindrome_word(string s)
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

class LinePalindrome
{
	// Difference? Gotta cleanup string as -> Only Alpha-numeric allowed with no whitespace

	bool is_alphanumeric(char ch)
	{
		return (ch >= 'a' && ch <= 'z') ||
			   (ch >= 'A' && ch <= 'Z') ||
			   (ch >= '0' && ch <= '9');
	}

	char to_lower_char(char ch)
	{
		if (ch >= 'A' && ch <= 'Z')
		{
			return char(ch + 32);
		}

		return ch;
	}

public:
	bool is_palindrome(string s)
	{
		string cleaned = "";

		for (char ch : s)
		{
			if (is_alphanumeric(ch))
			{
				cleaned += to_lower_char(ch);
			}
		}

		string reversed_string = cleaned;

		reverse(reversed_string.begin(), reversed_string.end());

		return cleaned == reversed_string;
	}
};

int main()
{
	string s;
	cout << "Single Word >> ";
	cin >> s;

	cout << boolalpha << is_palindrome_word(s) << endl;

	cin.ignore(numeric_limits<streamsize>::max(), '\n');

	cout << "Full Sentence >> ";
	getline(cin, s);

	LinePalindrome obj;
	cout << boolalpha << obj.is_palindrome(s) << endl;

	return 0;
}
