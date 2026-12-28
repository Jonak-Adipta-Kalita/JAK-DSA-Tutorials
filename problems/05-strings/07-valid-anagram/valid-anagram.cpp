#include <iostream>
#include <string>
#include <algorithm>
#include <unordered_map>
using namespace std;

bool is_anagram_bruteforce(string s, string t)
{
	// Sort s & t and check if they are equal

	if (s.size() != t.size())
		return false;

	sort(s.begin(), s.end());
	sort(t.begin(), t.end());

	if (s == t)
		return true;

	return false;
}

bool is_anagram_optimal(string s, string t)
{
	// Add the frequencies of chars in "s" and then subtract that of "t", and check if any frequency is non-zero

	if (s.size() != t.size())
		return false;

	unordered_map<char, int> frequencies;

	for (char it : s)
	{
		frequencies[it]++;
	}

	for (char it : t)
	{
		frequencies[it]--;
	}

	for (auto it : frequencies)
	{
		if (it.second != 0)
			return false;
	}

	return true;
}

int main()
{
	string s, t;
	cout << ">> ";
	cin >> s >> t;

	cout << boolalpha << is_anagram_bruteforce(s, t) << endl;
	cout << boolalpha << is_anagram_optimal(s, t) << endl;

	return 0;
}
