#include <bits/stdc++.h>
using namespace std;

int sum_highest_lowest_frequency(vector<int> &a)
{
	if (a.empty())
		return -1;

	int n = a.size();
	int maxFreq = 0;
	int minFreq = n;

	unordered_map<int, int> frequencies;

	for (int num : a)
	{
		frequencies[num]++;
	}

	for (auto it : frequencies)
	{
		int freq = it.second;

		maxFreq = max(maxFreq, freq);
		minFreq = min(minFreq, freq);
	}

	return maxFreq + minFreq;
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

	cout << sum_highest_lowest_frequency(a) << endl;

	return 0;
}
