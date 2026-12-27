#include <bits/stdc++.h>
using namespace std;

string longest_common_prefix_bruteforce(vector<string> &words)
{
	if (words.empty())
		return "";

	sort(words.begin(), words.end());

	string first = words.front();
	string last = words.back();

	int length = 0;
	while (length < first.size() && length < last.size() && first[length] == last[length])
	{
		length++;
	}

	return first.substr(0, length);
}

string longest_common_prefix_optimal(vector<string> &words)
{
	if (words.empty())
		return "";

	string first = words[0];

	for (int i = 0; i < first.size(); i++)
	{
		for (int row = 1; row < words.size(); row++)
		{
			if (i >= words[row].size() || words[row][i] != first[i])
			{
				return first.substr(0, i);
			}
		}
	}

	return first;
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

	cout << longest_common_prefix_bruteforce(words) << endl;
	cout << longest_common_prefix_optimal(words) << endl;

	return 0;
}
