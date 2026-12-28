#include <iostream>
#include <string>
#include <unordered_map>
using namespace std;

bool is_isomorphic(string s, string t)
{
	if (s.length() != t.length())
		return false;

	unordered_map<char, char> s_to_t;
	unordered_map<char, char> t_to_s;

	for (int i = 0; i < s.length(); i++)
	{
		char source = s[i];
		char target = t[i];

		if (s_to_t.count(source) && s_to_t[source] != target)
		{
			return false;
		}

		if (t_to_s.count(target) && t_to_s[target] != source)
		{
			return false;
		}

		s_to_t[source] = target;
		t_to_s[target] = source;
	}

	return true;
}

int main()
{
	string s, t;
	cout << ">> ";
	cin >> s >> t;

	cout << boolalpha << is_isomorphic(s, t) << endl;

	return 0;
}
