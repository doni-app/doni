# syntax=docker/dockerfile:1
# Kafka Connect com o Debezium para Postgres (ADR 0020). O Tilt monta esta
# imagem e o Strimzi roda (KafkaConnect.spec.image). A versão do Kafka tem de
# ser a mesma do cluster (infra/kafka/kafka.yaml).
FROM quay.io/strimzi/kafka:1.4.0-kafka-4.4.0@sha256:701c73e93a5f3b0036b1007332eaa7a333aa164be9e623297062f9b3fda010a0

# O plugin do Debezium, conferido pelo SHA-256 (o mesmo arquivo do SHA-1
# publicado no Maven Central). Traz também o Outbox Event Router.
ADD --checksum=sha256:0b2ec2bb5b84dacf4501773aca754bba05c299ca2ae278985f1af260460af955 \
	https://repo1.maven.org/maven2/io/debezium/debezium-connector-postgres/3.7.1.Final/debezium-connector-postgres-3.7.1.Final-plugin.tar.gz \
	/tmp/debezium.tar.gz
USER root:root
RUN mkdir -p /opt/kafka/plugins \
	&& tar -xzf /tmp/debezium.tar.gz -C /opt/kafka/plugins \
	&& rm /tmp/debezium.tar.gz
USER 1001
