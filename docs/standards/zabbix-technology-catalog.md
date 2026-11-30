# Catalogo completo de tecnologias e exporters OTEX

Este catalogo e a lista canonica de tecnologias monitoraveis pelo Zabbix 8.0 e da correspondencia obrigatoria de nomes de exporters OTEX.

## Fonte e criterios

- Fonte primaria: repositorio oficial `zabbix/zabbix`, branch `release/8.0`, diretorio `templates/`.
- Referencia: documentacao oficial `Templates out of the box` do Zabbix 8.0.
- Inclusoes explicitas solicitadas: Traefik e Spring Boot.
- Variantes de metodo (`agent`, `agent2`, `active`, `http`, `jmx`, `snmp`, `odbc`, `ipmi`, `vmware`, `otlp`) sao deduplicadas em um unico exporter por tecnologia.
- Nenhum nome reservado implica implementacao, contrato ou metrica existente.

## Correspondencia completa

| Tecnologia | Categoria | Nome OTEX oficial | Aliases de template | Estado | Contrato | Fonte/observacao |
| --- | --- | --- | --- | --- | --- | --- |
| Acronis | Aplicacao | `otex-acronis` | acronis | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/app/acronis |
| Activemq | Aplicacao | `otex-activemq` | activemq_jmx | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/app/activemq_jmx |
| Apache | Aplicacao | `otex-apache` | apache_agent, apache_agent_active, apache_http | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/app/apache_agent, https://github.com/zabbix/zabbix/tree/release/8.0/templates/app/apache_agent_active |
| Aranet | Aplicacao | `otex-aranet` | aranet_http | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/app/aranet_http |
| Ceph | Aplicacao | `otex-ceph` | ceph_agent2 | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/app/ceph_agent2 |
| Certificate | Aplicacao | `otex-certificate` | certificate_agent2, certificate_agent2_active | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/app/certificate_agent2, https://github.com/zabbix/zabbix/tree/release/8.0/templates/app/certificate_agent2_active |
| Claude | Aplicacao | `otex-claude` | claude_api_http | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/app/claude_api_http |
| Cloudflare | Aplicacao | `otex-cloudflare` | cloudflare_http | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/app/cloudflare_http |
| Consul | Aplicacao | `otex-consul` | consul_http | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/app/consul_http |
| Controlm | Aplicacao | `otex-controlm` | controlm_http | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/app/controlm_http |
| Docker | Aplicacao | `otex-docker` | docker | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/app/docker |
| Elasticsearch | Aplicacao | `otex-elasticsearch` | elasticsearch_http | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/app/elasticsearch_http |
| Envoy Proxy | Aplicacao | `otex-envoy-proxy` | envoy_proxy_http, envoy_proxy_otlp | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/app/envoy_proxy_http, https://github.com/zabbix/zabbix/tree/release/8.0/templates/app/envoy_proxy_otlp |
| Etcd | Aplicacao | `otex-etcd` | etcd_http | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/app/etcd_http |
| Exchange | Aplicacao | `otex-exchange` | exchange, exchange_active | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/app/exchange, https://github.com/zabbix/zabbix/tree/release/8.0/templates/app/exchange_active |
| Generic Java | Aplicacao | `otex-generic-java` | generic_java_jmx | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/app/generic_java_jmx |
| Gitlab | Aplicacao | `otex-gitlab` | gitlab_http | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/app/gitlab_http |
| HAProxy | Aplicacao | `otex-haproxy` | haproxy_agent, haproxy_http | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/app/haproxy_agent, https://github.com/zabbix/zabbix/tree/release/8.0/templates/app/haproxy_http |
| Hadoop | Aplicacao | `otex-hadoop` | hadoop_http | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/app/hadoop_http |
| Hyper V | Aplicacao | `otex-hyper-v` | hyper_v | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/app/hyper_v |
| IIS | Aplicacao | `otex-iis` | iis_agent, iis_agent_active | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/app/iis_agent, https://github.com/zabbix/zabbix/tree/release/8.0/templates/app/iis_agent_active |
| Jenkins | Aplicacao | `otex-jenkins` | jenkins | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/app/jenkins |
| Jira Datacenter | Aplicacao | `otex-jira-datacenter` | jira_datacenter_jmx | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/app/jira_datacenter_jmx |
| Kafka | Aplicacao | `otex-kafka` | kafka_jmx | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/app/kafka_jmx |
| Kubernetes | Aplicacao | `otex-kubernetes` | kubernetes_cluster_http, kubernetes_http | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/app/kubernetes_cluster_http, https://github.com/zabbix/zabbix/tree/release/8.0/templates/app/kubernetes_http |
| Memcached | Aplicacao | `otex-memcached` | memcached | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/app/memcached |
| Ms365 | Aplicacao | `otex-ms365` | ms365_http | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/app/ms365_http |
| Nextcloud | Aplicacao | `otex-nextcloud` | nextcloud | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/app/nextcloud |
| Nginx | Aplicacao | `otex-nginx` | nginx_agent, nginx_agent_active, nginx_http | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/app/nginx_agent, https://github.com/zabbix/zabbix/tree/release/8.0/templates/app/nginx_agent_active |
| Nginx Plus | Aplicacao | `otex-nginx-plus` | nginx_plus_http | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/app/nginx_plus_http |
| Nomad | Aplicacao | `otex-nomad` | nomad | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/app/nomad |
| Nutanix | Aplicacao | `otex-nutanix` | nutanix_http | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/app/nutanix_http |
| Nvidia | Aplicacao | `otex-nvidia` | nvidia_agent2, nvidia_agent2_active | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/app/nvidia_agent2, https://github.com/zabbix/zabbix/tree/release/8.0/templates/app/nvidia_agent2_active |
| OTLP | Aplicacao | `otex-otlp` | otlp | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/app/otlp |
| Openai Platform | Aplicacao | `otex-openai-platform` | openai_platform_http | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/app/openai_platform_http |
| Openrouter | Aplicacao | `otex-openrouter` | openrouter | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/app/openrouter |
| Openshift | Aplicacao | `otex-openshift` | openshift_cluster_http | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/app/openshift_cluster_http |
| Openweathermap | Aplicacao | `otex-openweathermap` | openweathermap_http | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/app/openweathermap_http |
| Opnsense | Aplicacao | `otex-opnsense` | opnsense_snmp | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/app/opnsense_snmp |
| Pfsense | Aplicacao | `otex-pfsense` | pfsense_snmp | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/app/pfsense_snmp |
| Php-Fpm | Aplicacao | `otex-php-fpm` | php-fpm_agent, php-fpm_agent_active, php-fpm_http | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/app/php-fpm_agent, https://github.com/zabbix/zabbix/tree/release/8.0/templates/app/php-fpm_agent_active |
| Podman | Aplicacao | `otex-podman` | podman | ativo 0.3.0 | `podman.inventory.v2.0.0` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/app/podman |
| Process | Aplicacao | `otex-process` | process | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/app/process |
| Proxmox | Aplicacao | `otex-proxmox` | proxmox | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/app/proxmox |
| RabbitMQ | Aplicacao | `otex-rabbitmq` | rabbitmq_agent, rabbitmq_http | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/app/rabbitmq_agent, https://github.com/zabbix/zabbix/tree/release/8.0/templates/app/rabbitmq_http |
| Rdap | Aplicacao | `otex-rdap` | rdap | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/app/rdap |
| Sharepoint | Aplicacao | `otex-sharepoint` | sharepoint_http | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/app/sharepoint_http |
| Spring Boot | Aplicacao | `otex-springboot` | solicitado pelo usuario | reservado, solicitado explicitamente | `nao definido` | https://www.zabbix.com/integrations |
| Squid | Aplicacao | `otex-squid` | squid_snmp | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/app/squid_snmp |
| Systemd | Aplicacao | `otex-systemd` | systemd | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/app/systemd |
| Tomcat | Aplicacao | `otex-tomcat` | tomcat_jmx | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/app/tomcat_jmx |
| Traefik | Aplicacao | `otex-traefik` | solicitado pelo usuario | reservado, solicitado explicitamente | `nao definido` | https://www.zabbix.com/integrations |
| Travis Ci | Aplicacao | `otex-travis-ci` | travis_ci_http | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/app/travis_ci_http |
| Truenas | Aplicacao | `otex-truenas` | truenas_snmp | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/app/truenas_snmp |
| VMware | Aplicacao | `otex-vmware` | vmware | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/app/vmware |
| Vault | Aplicacao | `otex-vault` | vault_http | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/app/vault_http |
| Veeam | Aplicacao | `otex-veeam` | veeam | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/app/veeam |
| Vmware Fqdn | Aplicacao | `otex-vmware-fqdn` | vmware_fqdn | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/app/vmware_fqdn |
| Website Browser | Aplicacao | `otex-website-browser` | website_browser | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/app/website_browser |
| Wildfly Domain | Aplicacao | `otex-wildfly-domain` | wildfly_domain_jmx | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/app/wildfly_domain_jmx |
| Wildfly Server | Aplicacao | `otex-wildfly-server` | wildfly_server_jmx | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/app/wildfly_server_jmx |
| Zabbix | Aplicacao | `otex-zabbix` | zabbix_agent | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/app/zabbix_agent |
| Zabbix Proxy | Aplicacao | `otex-zabbix-proxy` | zabbix_proxy | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/app/zabbix_proxy |
| Zabbix Server | Aplicacao | `otex-zabbix-server` | zabbix_server | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/app/zabbix_server |
| ZooKeeper | Aplicacao | `otex-zookeeper` | zookeeper_http | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/app/zookeeper_http |
| Github | Aplicacao, MEDIA | `otex-github` | github, github_http | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/app/github_http, https://github.com/zabbix/zabbix/tree/release/8.0/templates/media/github |
| Glpi | Aplicacao, MEDIA | `otex-glpi` | glpi, glpi_http | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/app/glpi_http, https://github.com/zabbix/zabbix/tree/release/8.0/templates/media/glpi |
| Mantisbt | Aplicacao, MEDIA | `otex-mantisbt` | mantisbt, mantisbt_http | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/app/mantisbt_http, https://github.com/zabbix/zabbix/tree/release/8.0/templates/media/mantisbt |
| Cassandra | Banco de dados | `otex-cassandra` | cassandra_jmx | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/db/cassandra_jmx |
| Clickhouse | Banco de dados | `otex-clickhouse` | clickhouse_http | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/db/clickhouse_http |
| Cockroachdb | Banco de dados | `otex-cockroachdb` | cockroachdb_http | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/db/cockroachdb_http |
| Gridgain | Banco de dados | `otex-gridgain` | gridgain_jmx | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/db/gridgain_jmx |
| Ignite | Banco de dados | `otex-ignite` | ignite_jmx | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/db/ignite_jmx |
| InfluxDB | Banco de dados | `otex-influxdb` | influxdb_http | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/db/influxdb_http |
| MariaDB | Banco de dados | `otex-mariadb` | mariadb_agent, mariadb_agent_active, mariadb_odbc | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/db/mariadb_agent, https://github.com/zabbix/zabbix/tree/release/8.0/templates/db/mariadb_agent_active |
| Microsoft SQL Server | Banco de dados | `otex-mssql` | mssql_agent2, mssql_odbc | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/db/mssql_agent2, https://github.com/zabbix/zabbix/tree/release/8.0/templates/db/mssql_odbc |
| MongoDB | Banco de dados | `otex-mongodb` | mongodb, mongodb_cluster | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/db/mongodb, https://github.com/zabbix/zabbix/tree/release/8.0/templates/db/mongodb_cluster |
| MySQL | Banco de dados | `otex-mysql` | mysql_agent, mysql_agent2, mysql_agent2_active, mysql_agent_active, mysql_odbc | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/db/mysql_agent, https://github.com/zabbix/zabbix/tree/release/8.0/templates/db/mysql_agent2 |
| Oracle | Banco de dados | `otex-oracle` | oracle_agent2, oracle_odbc | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/db/oracle_agent2, https://github.com/zabbix/zabbix/tree/release/8.0/templates/db/oracle_odbc |
| Percona | Banco de dados | `otex-percona` | percona_agent, percona_agent_active, percona_odbc | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/db/percona_agent, https://github.com/zabbix/zabbix/tree/release/8.0/templates/db/percona_agent_active |
| PostgreSQL | Banco de dados | `otex-postgresql` | postgresql_agent, postgresql_agent2, postgresql_agent2_active, postgresql_agent_active, postgresql_odbc | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/db/postgresql_agent, https://github.com/zabbix/zabbix/tree/release/8.0/templates/db/postgresql_agent2 |
| Redis | Banco de dados | `otex-redis` | redis | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/db/redis |
| Tidb | Banco de dados | `otex-tidb` | tidb_http | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/db/tidb_http |
| Yugabytedb | Banco de dados | `otex-yugabytedb` | yugabytedb_http | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/db/yugabytedb_http |
| Hikvision | CCTV | `otex-hikvision` | hikvision | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/cctv/hikvision |
| Discord | MEDIA | `otex-discord` | discord | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/media/discord |
| Event Driven Ansible | MEDIA | `otex-event-driven-ansible` | event_driven_ansible | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/media/event_driven_ansible |
| Ilert | MEDIA | `otex-ilert` | ilert | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/media/ilert |
| Itop | MEDIA | `otex-itop` | itop | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/media/itop |
| Jira | MEDIA | `otex-jira` | jira | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/media/jira |
| Jira Service Management | MEDIA | `otex-jira-service-management` | jira_service_management | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/media/jira_service_management |
| Line | MEDIA | `otex-line` | line | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/media/line |
| Manageengine Servicedesk | MEDIA | `otex-manageengine-servicedesk` | manageengine_servicedesk | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/media/manageengine_servicedesk |
| Mattermost | MEDIA | `otex-mattermost` | mattermost | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/media/mattermost |
| Maximo Service Request | MEDIA | `otex-maximo-service-request` | maximo_service_request | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/media/maximo_service_request |
| Msteams-Workflow | MEDIA | `otex-msteams-workflow` | msteams-workflow | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/media/msteams-workflow |
| Opsgenie | MEDIA | `otex-opsgenie` | opsgenie | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/media/opsgenie |
| Otrs Ce | MEDIA | `otex-otrs-ce` | otrs_ce | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/media/otrs_ce |
| Pagerduty | MEDIA | `otex-pagerduty` | pagerduty | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/media/pagerduty |
| Pushover | MEDIA | `otex-pushover` | pushover | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/media/pushover |
| Redmine | MEDIA | `otex-redmine` | redmine | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/media/redmine |
| Rocketchat | MEDIA | `otex-rocketchat` | rocketchat | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/media/rocketchat |
| Servicenow | MEDIA | `otex-servicenow` | servicenow | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/media/servicenow |
| Signl4 | MEDIA | `otex-signl4` | signl4 | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/media/signl4 |
| Slack | MEDIA | `otex-slack` | slack | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/media/slack |
| Solarwinds | MEDIA | `otex-solarwinds` | solarwinds | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/media/solarwinds |
| Sysaid | MEDIA | `otex-sysaid` | sysaid | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/media/sysaid |
| Telegram | MEDIA | `otex-telegram` | telegram | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/media/telegram |
| Topdesk | MEDIA | `otex-topdesk` | topdesk | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/media/topdesk |
| Victorops | MEDIA | `otex-victorops` | victorops | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/media/victorops |
| Zammad | MEDIA | `otex-zammad` | zammad | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/media/zammad |
| Zendesk | MEDIA | `otex-zendesk` | zendesk | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/media/zendesk |
| Aws | Nuvem | `otex-AWS` | AWS | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/cloud/AWS |
| Azure | Nuvem | `otex-azure` | azure_http | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/cloud/azure_http |
| Gcp | Nuvem | `otex-gcp` | gcp | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/cloud/gcp |
| Openstack | Nuvem | `otex-openstack` | openstack | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/cloud/openstack |
| Oracle Cloud | Nuvem | `otex-oracle-cloud` | oracle_cloud | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/cloud/oracle_cloud |
| Apc | POWER | `otex-apc` | apc | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/power/apc |
| Alcatel Timetra | Rede | `otex-alcatel-timetra` | alcatel_timetra_snmp | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/net/alcatel_timetra_snmp |
| Arista | Rede | `otex-arista` | arista_snmp | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/net/arista_snmp |
| Aruba | Rede | `otex-aruba` | aruba | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/net/aruba |
| Brocade Fc Sw | Rede | `otex-brocade-fc-sw` | brocade_fc_sw_snmp | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/net/brocade_fc_sw_snmp |
| Brocade Foundry Sw | Rede | `otex-brocade-foundry-sw` | brocade_foundry_sw_snmp | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/net/brocade_foundry_sw_snmp |
| Checkpoint | Rede | `otex-checkpoint` | checkpoint | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/net/checkpoint |
| Ciena | Rede | `otex-ciena` | ciena | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/net/ciena |
| Cisco | Rede | `otex-cisco` | cisco | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/net/cisco |
| Cradlepoint | Rede | `otex-cradlepoint` | cradlepoint | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/net/cradlepoint |
| Dell Force S Series | Rede | `otex-dell-force-s-series` | dell_force_s_series_snmp | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/net/dell_force_s_series_snmp |
| Dlink Des | Rede | `otex-dlink-des` | dlink_des_snmp | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/net/dlink_des_snmp |
| Dlink Des7200 | Rede | `otex-dlink-des7200` | dlink_des7200_snmp | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/net/dlink_des7200_snmp |
| Extreme | Rede | `otex-extreme` | extreme_snmp | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/net/extreme_snmp |
| F5 Bigip | Rede | `otex-f5-bigip` | f5_bigip_snmp | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/net/f5_bigip_snmp |
| Fortinet | Rede | `otex-fortinet` | fortinet | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/net/fortinet |
| Generic | Rede | `otex-generic` | generic_snmp, generic_snmp_snmp | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/net/generic_snmp, https://github.com/zabbix/zabbix/tree/release/8.0/templates/net/generic_snmp_snmp |
| Hp Hh3C | Rede | `otex-hp-hh3c` | hp_hh3c_snmp | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/net/hp_hh3c_snmp |
| Hp Hpn | Rede | `otex-hp-hpn` | hp_hpn_snmp | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/net/hp_hpn_snmp |
| Huawei | Rede | `otex-huawei` | huawei_snmp | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/net/huawei_snmp |
| Huawei Ar600 | Rede | `otex-huawei-ar600` | huawei_ar600_snmp | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/net/huawei_ar600_snmp |
| Icmp Ping | Rede | `otex-icmp-ping` | icmp_ping | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/net/icmp_ping |
| Intel Qlogic Infiniband | Rede | `otex-intel-qlogic-infiniband` | intel_qlogic_infiniband_snmp | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/net/intel_qlogic_infiniband_snmp |
| Juniper | Rede | `otex-juniper` | juniper_snmp | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/net/juniper_snmp |
| Juniper Mx | Rede | `otex-juniper-mx` | juniper_mx_snmp | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/net/juniper_mx_snmp |
| Juniper Mx Netconf | Rede | `otex-juniper-mx-netconf` | juniper_mx_netconf | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/net/juniper_mx_netconf |
| Mellanox | Rede | `otex-mellanox` | mellanox_snmp | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/net/mellanox_snmp |
| Meraki | Rede | `otex-meraki` | meraki_http | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/net/meraki_http |
| Mikrotik | Rede | `otex-mikrotik` | mikrotik | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/net/mikrotik |
| Morningstar | Rede | `otex-morningstar` | morningstar | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/net/morningstar |
| Netgear | Rede | `otex-netgear` | netgear_snmp | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/net/netgear_snmp |
| Paloalto | Rede | `otex-paloalto` | paloalto | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/net/paloalto |
| Qtech | Rede | `otex-qtech` | qtech_snmp | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/net/qtech_snmp |
| Ribbon | Rede | `otex-ribbon` | ribbon | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/net/ribbon |
| Stormshield Sns | Rede | `otex-stormshield-sns` | stormshield_sns | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/net/stormshield_sns |
| Tplink | Rede | `otex-tplink` | tplink_snmp | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/net/tplink_snmp |
| Ubiquiti Airos | Rede | `otex-ubiquiti-airos` | ubiquiti_airos_snmp | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/net/ubiquiti_airos_snmp |
| Velocloud | Rede | `otex-velocloud` | velocloud_http | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/net/velocloud_http |
| Vyatta Virtual Router | Rede | `otex-vyatta-virtual-router` | vyatta_virtual_router | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/net/vyatta_virtual_router |
| Zyxel | Rede | `otex-zyxel` | zyxel_snmp | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/net/zyxel_snmp |
| Hpe Msa2040 | SAN | `otex-hpe-msa2040` | hpe_msa2040_http | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/san/hpe_msa2040_http |
| Hpe Msa2060 | SAN | `otex-hpe-msa2060` | hpe_msa2060_http | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/san/hpe_msa2060_http |
| Hpe Primera | SAN | `otex-hpe-primera` | hpe_primera_http | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/san/hpe_primera_http |
| Huawei 5300V5 | SAN | `otex-huawei-5300v5` | huawei_5300v5_snmp | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/san/huawei_5300v5_snmp |
| Huawei Dorado | SAN | `otex-huawei-dorado` | huawei_dorado_snmp | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/san/huawei_dorado_snmp |
| Netapp Aff A700 | SAN | `otex-netapp-aff-a700` | netapp_aff_a700_http | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/san/netapp_aff_a700_http |
| Netapp Fas3220 | SAN | `otex-netapp-fas3220` | netapp_fas3220_snmp | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/san/netapp_fas3220_snmp |
| Pure Storage Flasharray | SAN | `otex-pure-storage-flasharray` | pure_storage_flasharray | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/san/pure_storage_flasharray |
| Chassis | SERVER | `otex-chassis` | chassis_ipmi | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/server/chassis_ipmi |
| Cisco Ucs | SERVER | `otex-cisco-ucs` | cisco_ucs_snmp | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/server/cisco_ucs_snmp |
| Cisco Ucs Manager | SERVER | `otex-cisco-ucs-manager` | cisco_ucs_manager_snmp | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/server/cisco_ucs_manager_snmp |
| Dell | SERVER | `otex-dell` | dell | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/server/dell |
| Dell Idrac | SERVER | `otex-dell-idrac` | dell_idrac_snmp | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/server/dell_idrac_snmp |
| Hp | SERVER | `otex-hp` | hp | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/server/hp |
| Hp Ilo | SERVER | `otex-hp-ilo` | hp_ilo_snmp | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/server/hp_ilo_snmp |
| Hpe Ilo | SERVER | `otex-hpe-ilo` | hpe_ilo_http | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/server/hpe_ilo_http |
| Hpe Synergy | SERVER | `otex-hpe-synergy` | hpe_synergy_http | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/server/hpe_synergy_http |
| Ibm Imm | SERVER | `otex-ibm-imm` | ibm_imm_snmp | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/server/ibm_imm_snmp |
| Intel Sr1530 | SERVER | `otex-intel-sr1530` | intel_sr1530_ipmi | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/server/intel_sr1530_ipmi |
| Intel Sr1630 | SERVER | `otex-intel-sr1630` | intel_sr1630_ipmi | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/server/intel_sr1630_ipmi |
| Smart | SERVER | `otex-smart` | smart_agent2, smart_agent2_active | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/server/smart_agent2, https://github.com/zabbix/zabbix/tree/release/8.0/templates/server/smart_agent2_active |
| Supermicro Aten | SERVER | `otex-supermicro-aten` | supermicro_aten_snmp | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/server/supermicro_aten_snmp |
| AIX | Sistema operacional | `otex-aix` | aix | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/os/aix |
| FreeBSD | Sistema operacional | `otex-freebsd` | freebsd | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/os/freebsd |
| Hp-Ux | Sistema operacional | `otex-hp-ux` | hp-ux | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/os/hp-ux |
| Linux | Sistema operacional | `otex-linux` | linux, linux_active, linux_snmp | ativo 0.2.0 | `linux.inventory.v1.0.0` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/os/linux, https://github.com/zabbix/zabbix/tree/release/8.0/templates/os/linux_active |
| Linux Prom | Sistema operacional | `otex-linux-prom` | linux_prom | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/os/linux_prom |
| Openbsd | Sistema operacional | `otex-openbsd` | openbsd | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/os/openbsd |
| Solaris | Sistema operacional | `otex-solaris` | solaris | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/os/solaris |
| Windows | Sistema operacional | `otex-windows` | windows_agent, windows_agent_active, windows_snmp | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/os/windows_agent, https://github.com/zabbix/zabbix/tree/release/8.0/templates/os/windows_agent_active |
| macOS | Sistema operacional | `otex-macos` | macos | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/os/macos |
| Asterisk | TEL | `otex-asterisk` | asterisk_http | reservado | `nao definido` | https://github.com/zabbix/zabbix/tree/release/8.0/templates/tel/asterisk_http |

## Tecnologias explicitamente solicitadas

| Tecnologia | Nome OTEX oficial | Observacao |
| --- | --- | --- |
| Traefik | `otex-traefik` | Nome reservado para o exporter de Traefik. |
| Spring Boot | `otex-springboot` | Nome reservado para o exporter de aplicacoes Spring Boot. |

## Exporters ativos

| Nome OTEX | Versao | Contrato |
| --- | --- | --- |
| `otex-gglobal` | 0.1.0 | sem contrato versionado |
| `otex-podman` | 0.3.0 | `podman.inventory.v2.0.0` |
| `otex-linux` | 0.2.0 | `linux.inventory.v1.0.0` |
| `otex-proxmox-ve` | 0.1.0 | `proxmox_ve.inventory.v1.0.0` |
| `otex-proxmox-pbs` | 0.1.0 | `proxmox_pbs.inventory.v1.0.0` |

## Regras de expansao

1. Um nome reservado so se torna modulo quando houver contrato de telemetria versionado, testes e release.
2. Nao criar metricas inventadas para technologies sem implementacao.
3. O campo `source` do lote deve ser sempre o nome OTEX oficial.
4. Novos modulos seguem `otex-<tecnologia>/`, modulo Go `github.com/rsdenck/otex/otex-<tecnologia>`, binario `otex-<tecnologia>` e tag `otex-<tecnologia>/vX.Y.Z`.

## Validacao

- Total de tecnologias unicas catalogadas: 189.
- Total de tecnologias extraidas dos templates oficiais: {len([r for r in rows if "solicitado pelo usuario" not in r[6]])}.
- Inclusoes explicitas: 2.
- Comando usado: `gh api repos/zabbix/zabbix/git/trees/release/8.0?recursive=1`.
