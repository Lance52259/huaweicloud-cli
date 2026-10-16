# ShowLink

查询连接接口。

- 云服务：CDM（CDM）
- 接口版本：v1
- 请求方式：`GET /v1.1/{{project_id}}/clusters/{{cluster_id}}/cdm/link/{{link_name}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    集群ID
  --link_name
    required    string    path    连接名称
```

## 请求示例

```bash
hcloud CDM ShowLink --cli-profile=profileName --project_id=value --cluster_id=value --link_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  links.[N].link-config-values.configs.[N].inputs.[N].name
    string    参数名
  links.[N].link-config-values.configs.[N].inputs.[N].value
    object    参数值
  links.[N].link-config-values.configs.[N].inputs.[N].type
    string    值类型
  links.[N].link-config-values.configs.[N].name
    string    配置名称：源端作业的配置名称为“fromJobConfig”。目的端作业的配置名称为“toJobConfig”,连接的配置名称固定为“linkConfig”。
  links.[N].link-config-values.configs.[N].id
    integer    配置ID
  links.[N].link-config-values.configs.[N].type
    string    配置类型
  links.[N].link-config-values.extended-configs.name
    string    名称
  links.[N].link-config-values.extended-configs.value
    string    值
  links.[N].link-config-values.validators.[N]
    array<string>    校验器
  links.[N].creation-user
    string    创建连接的用户
  links.[N].name
    string    连接名称
  links.[N].id
    integer    连接ID
  links.[N].creation-date
    integer    创建连接的时间
  links.[N].connector-name
    string    连接器名称，对应的连接参数如下：generic-jdbc-connector：关系数据库连接。obs-connector：OBS连接、阿里云OSS连接。hdfs-connector：HDFS连接。hbase-connector：HBase连接、CloudTable连接。hive-connector：Hive连接。ftp-connector/sftp-connector：FTP/SFTP连接。mongodb-connector：MongoDB连接。redis-connector：Redis/DCS连接。nas-connector：NAS/SFS连接。kafka-connector：Kafka连接。dis-connector：DIS连接。elasticsearch-connector：Elasticsearch/云搜索服务连接。dli-connector：DLI连接。opentsdb-connector：CloudTable OpenTSDB连接。http-connector：HTTP/HTTPS连接，该连接暂无连接参数。thirdparty-obs-connector：七牛云KODO/腾讯云COS连接、亚马逊对象存储连接。dms-kafka-connector：DMS Kafka连接
  links.[N].update-date
    integer    更新连接的时间
  links.[N].enabled
    boolean    是否激活连接，默认为“true”
  links.[N].update-user
    string    更新连接的用户
  fromTo-unMapping
    string    表/文件迁移不支持哪些数据源迁移到哪些数据源
  batchFromTo-mapping
    string    整库迁移支持哪些数据源迁移到哪些数据源
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "links": [
    {
      "connector-name": "sftp-connector",
      "creation-date": 1516674482640,
      "creation-user": "cdm",
      "enabled": true,
      "link-config-values": {
        "configs": [
          {
            "inputs": [
              {
                "mandatory": true,
                "name": "linkConfig.server",
                "size": 128,
                "type": "STRING",
                "value": "100.94.8.163"
              },
              {
                "defaultValue": 22,
                "mandatory": true,
                "name": "linkConfig.port",
                "type": "INTEGER",
                "value": 22
              },
              {
                "mandatory": true,
                "name": "linkConfig.username",
                "size": 32,
                "type": "STRING",
                "value": "root"
              },
              {
                "mandatory": true,
                "name": "linkConfig.password",
                "sensitive": true,
                "size": 32,
                "type": "STRING"
              }
            ],
            "name": "linkConfig"
          }
        ]
      },
      "name": "sftp_link",
      "update-date": 1516674476022,
      "update-user": "cdm"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
