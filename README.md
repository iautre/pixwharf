/usr/local/bin/pg_dump -c -h 127.0.0.1 -U root -p 5432 -d pixwharf -f /var/lib/postgresql/backup/pixwharf_db_dump_`date  +"%Y-%m-%d_%H_%M_%S"`.sql


