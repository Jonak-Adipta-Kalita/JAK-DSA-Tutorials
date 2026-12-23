#include <iostream>
#include <string>
using namespace std;

bool is_anagram(string s, string t)
{
	// TODO
	return false;
}

int main()
{
	string s, t;
	cout << ">> ";
	cin >> s >> t;

	cout << boolalpha << is_anagram(s, t) << endl;

	return 0;
}
