import os
import sys

def main():
    print("Running sample app inside docksmith!")
    print(f"MESSAGE={os.environ.get('MESSAGE', 'Not Set')}")
    
    # Write file to demonstrate rootfs filesystem isolation
    with open('/hello.txt', 'w') as f:
        f.write("test isolation")
    
    print("Wrote /hello.txt inside container isolated rootfs")
    sys.exit(0)

if __name__ == "__main__":
    main()
