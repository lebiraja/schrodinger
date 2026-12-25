# Using Studio on Linux

## Sign in

1. Start **UiPath Studio (Schrodinger)** from your app menu, or run `schrodinger run`. The first start
   takes a little longer.
2. Click **Sign in**. Your normal browser opens UiPath's login page. Sign in there, or create a free
   account.
3. Your browser asks whether it may open the link with Schrodinger. Allow it. Your password stays
   between the browser and UiPath, Schrodinger never sees it.
4. Studio shows your account. Click **Continue** if it asks, and pick **UiPath Studio** if you're
   asked for a profile.

![Studio's sign-in window](images/sign-in.png)

You stay signed in after closing Studio. If the browser never returns to Studio, see
[Troubleshooting](troubleshooting.md#the-browser-doesnt-return-to-studio).

## Your first workflow

1. On the start page, click **Process**, give it a name, keep **Windows** as compatibility, and click
   **Create**. The first project takes a while, because Studio downloads its activity packages.
2. In the designer, click the **+**, type `log message`, wait for the results and press Enter.

   ![Activity search in the designer](images/activity-search.png)

3. In **Message**, type `"Hello from Linux!"` with the quotes.
4. Press **F6** or click the play button. The message appears in the **Output** panel.

## Files and folders

Studio's Documents folder is `~/Schrodinger`, so projects end up in `~/Schrodinger/UiPath`. Files that
a workflow should read or write must be in there too. Studio can't see the rest of your home folder.

This prevents accidents, but **it isn't a security sandbox**. A program that knows it runs in Wine can
still reach your files, so only run workflows you trust.

## What a workflow can automate

Workflows run in a Windows world: they can use files in `~/Schrodinger`, the network, data, and
Windows programs in the same Wine prefix. They can't see or click Linux apps, and that includes your
Linux browser.

Choose **Windows** or **Cross-platform** for new projects, not **Windows - Legacy**.
