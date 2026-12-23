#include <iostream>
#include <string>
#include <vector>
using namespace std;

string longest_common_prefix(vector<string> &words)
{
	// TODO
	return "";
}

int main()
{
	int n;
	cout << ">> ";
	cin >> n;

	vector<string> words(n);
	cout << ">> ";
	for (string &word : words)
	{
		cin >> word;
	}

	cout << longest_common_prefix(words) << endl;

	return 0;
}
