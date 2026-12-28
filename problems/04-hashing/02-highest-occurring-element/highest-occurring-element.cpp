#include <bits/stdc++.h>
using namespace std;

int highest_occurring(vector<int> &a)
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
	for (auto it : frequency)
	{
		if (it.second > highestVal || (it.second == highestVal && it.first < highestKey))
		{
			highestKey = it.first;
			highestVal = it.second;
		}
	}

	return highestKey;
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

	cout << highest_occurring(a) << endl;

	return 0;
}
