#include <iostream>
#include <string>
using namespace std;

bool is_rotation_bruteforce(string s, string t)
{
	// Try every rotations of "s"

	if (s.length() != t.length())
		return false;

	if (s.empty() && t.empty())
		return true;

	for (int i = 0; i < s.length() - 1; i++)
	{
		string rotated = s.substr(i) + s.substr(0, i);

		if (rotated == t)
			return true;
	}

	return false;
}

bool is_rotation_optimal(string s, string t)
{
	// Do t+t, then check if "s" is a substring of that

	if (s.length() != t.length())
		return false;

	string joined = t + t;

	return joined.find(s) != string::npos;
}

int main()
{
	string s, t;
	cout << ">> ";
	cin >> s >> t;

	cout << boolalpha << is_rotation_bruteforce(s, t) << endl;
	cout << boolalpha << is_rotation_optimal(s, t) << endl;

	return 0;
}
