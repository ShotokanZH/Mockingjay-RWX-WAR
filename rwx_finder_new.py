import os
import sys
import pefile
import argparse
import concurrent.futures

def is_rwe_characteristics(characteristics):
    return (
        characteristics & pefile.SECTION_CHARACTERISTICS['IMAGE_SCN_MEM_READ'] and
        characteristics & pefile.SECTION_CHARACTERISTICS['IMAGE_SCN_MEM_WRITE'] and
        characteristics & pefile.SECTION_CHARACTERISTICS['IMAGE_SCN_MEM_EXECUTE']
    )

def process_file(file_path):
    rwe_sections = []
    try:
        pe = pefile.PE(file_path, fast_load=True)

        for section in pe.sections:
            if is_rwe_characteristics(section.Characteristics):
                rwe_sections.append(section.Name.decode('utf-8', errors='ignore').rstrip('\x00'))
                
    except Exception:
        return None

    if rwe_sections:
        return (file_path, rwe_sections)
    return None

def scan_directory(directory_path):
    print("[i] Creating the list of .dll files...")
    dll_files = []
    
    for root, _, files in os.walk(directory_path):
        for file_name in files:
            if file_name.lower().endswith(".dll"):
                dll_files.append(os.path.join(root, file_name))

    total_files = len(dll_files)
    print(f"[i] Found {total_files} DLLs. Starting parallel scan...")

    with concurrent.futures.ProcessPoolExecutor() as executor:
        results = executor.map(process_file, dll_files)

        for result in results:
            if result:
                file_path, sections = result
                print(f"\033[1;32m[i] Found RWX Sections in {file_path} \033[0m")
                for section in sections:
                    print(f"    [>] Section: {section}")
                print()

if __name__ == "__main__":
    parser = argparse.ArgumentParser(description="Scan directories for DLLs with RWX sections.")
    parser.add_argument("directory_path", help="The directory path to scan")
    args = parser.parse_args()

    if not os.path.isdir(args.directory_path):
        print(f"[!] Error: '{args.directory_path}' is not a valid directory.")
        sys.exit(1)
        
    scan_directory(args.directory_path)
    print("[i] Scan Finished!")