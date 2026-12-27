#include <bits/stdc++.h>
using namespace std;

int highest_occurring(vector<int> &a)
{
	if (a.empty())
		return -1;

	sort(a.begin(), a.end());

	// TODO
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
