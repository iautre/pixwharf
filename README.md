/usr/local/bin/pg_dump -c -h 127.0.0.1 -U root -p 5432 -d imgagent -f /var/lib/postgresql/backup/imgagent_db_dump_`date  +"%Y-%m-%d_%H_%M_%S"`.sql


