package mdb

import (
	"context"

	"github.com/cloudquery/plugin-sdk/v4/schema"
	"github.com/yandex-cloud/cq-source-yc/client"
	"github.com/yandex-cloud/go-genproto/yandex/cloud/mdb/kafka/v1"
)

func KafkaClusters() *schema.Table {
	return &schema.Table{
		Name:        "yc_mdb_kafka_clusters",
		Description: `https://cloud.yandex.ru/docs/managed-kafka/api-ref/grpc/cluster_service#Cluster1`,
		Multiplex:   client.FolderMultiplex(client.ServiceMDBKafka),
		Resolver:    fetchKafkaClusters,
		// List omits Config and Monitoring, so each cluster is re-fetched with Get.
		PreResourceResolver: getKafkaCluster,
		Transform:           client.TransformWithStruct(&kafka.Cluster{}, client.PrimaryKeyIdTransformer),
		Columns: schema.ColumnList{
			client.CloudIdColumn,
		},
		Relations: schema.Tables{KafkaTopics(), KafkaUsers(), KafkaHosts()},
	}
}

func fetchKafkaClusters(ctx context.Context, meta schema.ClientMeta, _ *schema.Resource, res chan<- interface{}) error {
	c := meta.(*client.Client)
	folderId := c.FolderId

	it := c.SDK.MDB().Kafka().Cluster().ClusterIterator(ctx, &kafka.ListClustersRequest{FolderId: folderId})
	for it.Next() {
		res <- it.Value()
	}

	return it.Error()
}

func getKafkaCluster(ctx context.Context, meta schema.ClientMeta, resource *schema.Resource) error {
	c := meta.(*client.Client)

	cluster, err := c.SDK.MDB().Kafka().Cluster().Get(ctx, &kafka.GetClusterRequest{
		ClusterId: resource.Item.(*kafka.Cluster).Id,
	})
	if err != nil {
		return err
	}

	resource.SetItem(cluster)
	return nil
}
