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

	int highestVal = 0;
	for (auto it : frequency)
	{
		highestVal = max(highestVal, it.second);
	}

	int secondKey = -1;
	int secondVal = 0;
	for (auto it : frequency)
	{
		if (it.second == highestVal)
			continue;

		if (it.second > secondVal || (it.second == secondVal && it.first < secondKey))
		{
			secondKey = it.first;
			secondVal = it.second;
		}
	}

	return secondKey;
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
