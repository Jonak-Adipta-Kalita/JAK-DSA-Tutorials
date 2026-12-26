#include <iostream>
#include <string>
using namespace std;

void reverse_string(string &s)
{
	int left = 0;
	int right = s.size() - 1;

	while (left < right)
	{
		swap(s[left], s[right]);
		left++;
		right--;
	}
}

int main()
{
	string s;
	cout << ">> ";
	cin >> s;

	reverse_string(s);

	cout << s << endl;

	return 0;
}
