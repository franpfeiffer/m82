# m82 sync server

`worker.js` is a small sync server you host yourself on Cloudflare Workers. The free plan is enough. It stores only data that m82 has already encrypted with your passphrase, so the server can't read it.

Deploy it as a Worker with a D1 database bound to it. Then, in m82, choose **Tools → Set Up Sync with a Server…** and enter the Worker's address and a passphrase. Use the same address and passphrase on your other computers.
