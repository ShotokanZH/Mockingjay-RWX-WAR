# Python vs Go: The "SUPER OPTIMIZED GOLANG VERSION™️" Myth

I wrote these two scripts (`rwx_finder_new.py` and `rwx_finder.go`) because of a post I saw on LinkedIn. Someone was claiming that the original Python implementation of an RWX section finder (specifically [this one from the Mockingjay repo](https://github.com/caueb/Mockingjay/blob/main/rwx_finder.py)) was "slow as fuck" compared to their unreleased, source-less Go version ("source: believe me bro").

Here is the original quote from LinkedIn:

> "In red teaming, every second your tool runs on a live target is a second the EDR gets to see it — memory scans, ETW events, behavioral hooks, all of it. As I was using a python script to find RWX sections in DLLs for shellcode injection to evade the EDRs, I noticed the script took forever. I converted the python script to go, and boom, it completed in a blink. Differene Between Go and Python execution is immense 1.24 seconds vs more than 6 minutes. Python might be easier and quick to write, but what you save in writing, you loose in execution. Besides, Go is much more quick to write than my personal choice of Rust.
>
> [I know python performance can be improved somewhat by different techniques. But it still doesn't comes anywhere near.]"
>
>![alt text](image.png)

Furthermore, their methodology was highly suspicious (SUS). The script executed by the tester in their example (`rwx_finder.py`) was clearly hand-modified because they were running it without passing any parameters. The original Mockingjay script explicitly expects a target path parameter to run. This suggests they were testing an altered, potentially broken version of the Python script to artificially inflate their claims.

**Moreover, they were comparing two completely different tools**—likely an optimized, purpose-built Go executable against a single-threaded, full-parsing Python script. You can't compare apples to oranges and blame the language. **So, I decided to write two identical implementations in two different languages.**

First, I rewrote the Python version, optimized it properly, and most importantly, **PARALLELIZE IT**, since the original script was strictly single-threaded and parsing the entire PE file unnecessarily. To ensure a completely fair, apples-to-apples comparison, I then made the exact same program in Golang to compare the two implementations side-by-side in the exact same environment.

## Optimizations Made to the Python Script

To fix the performance issues of the original script, I made the following modifications:

1. **Enabled `fast_load=True`**: In the original script, `pefile.PE(file_path)` parses the entire PE structure (Imports, Exports, Resources, etc.). By passing `fast_load=True`, the library skips parsing the data directories and only loads the headers and sections, making the load time virtually instantaneous.
2. **Multiprocessing**: Added `concurrent.futures.ProcessPoolExecutor` to bypass Python's Global Interpreter Lock (GIL). This allows the script to analyze multiple DLLs across all CPU cores simultaneously.
3. **Separated Discovery from Processing**: Instead of processing files sequentially as `os.walk` finds them, the script first gathers all `.dll` paths and then distributes the workload evenly to the process pool.
4. **Safe Decoding**: Changed string decoding to handle malformed, obfuscated, or packed section names safely (`.decode('utf-8', errors='ignore')`) without crashing the worker processes.

## How to Build and Run

### Golang
To build the Go script, compile it with the following command:
```powershell
go build -o rwx_scanner.exe rwx_scanner.go
```

Then, you can run it against your target directory:
```powershell
.\rwx_scanner.exe C:\Windows\system32\
```

### Python
To run the optimized Python script, use the `-BO` flags:
```powershell
python -BO .\rwx_finder_new.py C:\Windows\system32\
```

**Why the `-BO` flags?**
* **`-B`**: Tells Python **not** to write `.pyc` (bytecode cache) files on import. This prevents unnecessary disk I/O, which can slightly slow down short-lived scripts and clutter directories.
* **`-O`**: Turns on basic optimizations. Specifically, it ignores `assert` statements and skips code blocks dependent on the built-in `__debug__` variable. While it's a minor optimization, it ensures the script runs with as little runtime overhead as possible.

## Benchmark Results

Running both tools to scan the entirety of `C:\Windows\system32\` yielded the following results:

**Golang Execution:**
```powershell
PS C:\Users\user\Desktop> Measure-Command {.\rwx_scanner.exe C:\Windows\system32\}

Days              : 0
Hours             : 0
Minutes           : 0
Seconds           : 9
Milliseconds      : 75
Ticks             : 90751679
TotalDays         : 0.000105036665509259
TotalHours        : 0.00252087997222222
TotalMinutes      : 0.151252798333333
TotalSeconds      : 9.0751679
TotalMilliseconds : 9075.1679
```

**Python Execution:**
```powershell
PS C:\Users\user\Desktop> Measure-Command {python -BO .\rwx_finder_new.py C:\Windows\system32\}

Days              : 0
Hours             : 0
Minutes           : 0
Seconds           : 9
Milliseconds      : 987
Ticks             : 99876484
TotalDays         : 0.000115597782407407
TotalHours        : 0.00277434677777778
TotalMinutes      : 0.166460806666667
TotalSeconds      : 9.9876484
TotalMilliseconds : 9987.6484
```

## Conclusion

* **Golang:** ~9.075 seconds
* **Python:** ~9.987 seconds

The difference is absolutely negligible (less than a second difference when scanning thousands of files). When properly optimized—by disabling heavy default parsers and using true parallelization—Python handles the task practically as efficiently as Go. You don't necessarily need to rewrite your tooling in a compiled language to get acceptable performance; **_you just need to write better code._**