# minichain

I made a small blockchain for coffee shipments. Every shipment is a block in a chain, and each block holds the hash of the one before it, so if anyone changes an old shipment the chain breaks and you can see it.

It started as a big Fabric project with a network that never really ran. I rebuilt it as a small one that actually runs, with no network to set up. It is not Fabric, and it does not talk to a bank. It is a small chain that shows how the idea works, with the same two shipments I started with, Amina Farms to Dubai and Kiboko Growers to Riyadh.

You can add a shipment, see the whole chain, check if the chain is still good, and approve or reject a shipment like a bank would. Everything is saved in a file, so it is still there when you restart it.

To run it, you need Go, then type go run . in your terminal and open localhost:8080 in your browser. To check the chain, open the chain validate address. To run the tests, type go test ./... in your terminal.
