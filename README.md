/usr/local/bin/pg_dump -c -h 127.0.0.1 -U root -p 5432 -d imgcloud -f /var/lib/postgresql/backup/imgcloud_db_dump_`date  +"%Y-%m-%d_%H_%M_%S"`.sql


