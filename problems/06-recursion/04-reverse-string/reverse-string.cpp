#include <iostream>
#include <string>
using namespace std;

void reverse_string(string &s, size_t left, size_t right)
{
	if (left >= right)
		return;

	swap(s[left], s[right]);

	reverse_string(s, left + 1, right - 1);
}

int main()
{
	string s;
	cout << ">> ";
	cin >> s;

	reverse_string(s, 0, s.size() - 1);
	cout << s;

	return 0;
}
