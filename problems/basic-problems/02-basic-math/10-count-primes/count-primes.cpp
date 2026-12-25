#include <iostream>
#include <vector>
using namespace std;

// I am only gonna implement the Sieve of Eratosthenes, no reason in implementing the divisor b.s. ;-;

vector<int> count_primes(int n)
{
	if (n < 2)
		return {};

	vector<bool> prime(n + 1, true);
	prime[0] = false;
	prime[1] = false;

	for (int p = 2; p <= n / p; p++)
	{
		if (!prime[p])
		{
			continue;
		}

		for (int factor = p; factor <= n / p; factor++)
		{
			int multiple = p * factor;
			prime[multiple] = false;
		}
	}

	vector<int> primes;
	for (int i = 2; i <= n; ++i)
	{
		if (prime[i])
		{
			primes.push_back(i);
		}
	}

	return primes;
}

int main()
{
	int n;
	cout << ">> ";
	cin >> n;

	vector<int> primes = count_primes(n);

	for (int num : primes)
	{
		cout << num << " ";
	}

	cout << endl;

	return 0;
}
