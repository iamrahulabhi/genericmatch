# Trying the starter

Open the project folder in VS Code and follow the [setup instructions](../README.md). Choose **Terminal → Run Task → Run CLI example** to compare fictional equal-size packs. The defaults are ₹120 and ₹80. The CLI prints the difference in paise, so `4000 paise` means ₹40.

To try a different pair, run this command from the project root.

```sh
go run ./cmd/genericmatch -brand-paise 9000 -generic-paise 10000
```

The expected difference is −1000 paise. In this example, the second pack costs ₹10 more.

**Start web app** opens a development server for the fixed ₹120 and ₹80 example. The search, prescription, and store-location workflows are listed in the [project plan](project-plan.md).
