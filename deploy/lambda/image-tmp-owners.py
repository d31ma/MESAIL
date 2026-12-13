import sys
import tarfile


class ImageTmpOwners:
    @staticmethod
    def foreign_entries(archive: tarfile.TarFile, user_id: int) -> list[str]:
        found: list[str] = []
        for member in archive:
            if ImageTmpOwners.is_foreign(member, user_id):
                found.append("/" + member.name.strip("/"))
        return found

    @staticmethod
    def is_foreign(member: tarfile.TarInfo, user_id: int) -> bool:
        inside = member.name.strip("./").startswith("tmp/")
        return inside and member.uid != user_id

    @staticmethod
    def main() -> None:
        user_id = int(sys.argv[1])
        with tarfile.open(fileobj=sys.stdin.buffer, mode="r|") as archive:
            for line in ImageTmpOwners.foreign_entries(archive, user_id):
                print(line)


ImageTmpOwners.main()
