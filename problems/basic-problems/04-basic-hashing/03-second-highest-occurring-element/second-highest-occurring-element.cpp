#include <bits/stdc++.h>
using namespace std;

int second_highest_occurring(vector<int> &a)
{
	if (a.empty())
		return -1;

	sort(a.begin(), a.end());

	unordered_map<int, int> frequency;

	for (auto it : a)
	{
		frequency[it]++;
	}

	int highestKey = 0;
	int highestVal = 0;
	int prevHighestKey;

	for (auto it : frequency)
	{
		if (it.second > highestVal)
		{
			prevHighestKey = highestKey;
			highestKey = it.first;
			highestVal = it.second;
		}
	}

	return prevHighestKey;
}

int main()
{
	int n;
	cout << ">> ";
	cin >> n;

	vector<int> a(n);
	cout << ">> ";
	for (int &num : a)
	{
		cin >> num;
	}

	cout << second_highest_occurring(a) << endl;

	return 0;
}
