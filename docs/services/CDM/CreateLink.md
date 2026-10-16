# CreateLink

创建连接接口。

- 云服务：CDM（CDM）
- 接口版本：v1
- 请求方式：`POST /v1.1/{{project_id}}/clusters/{{cluster_id}}/cdm/link`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    集群ID
  --validate
    optional    string    query    为“true”时，此API仅校验参数是否正确，不创建连接
  --links.[N].connector-name
    required    string    body    连接器名称，对应的连接参数如下：generic-jdbc-connector：关系数据库连接。obs-connector：OBS连接、阿里云OSS连接。hdfs-connector：HDFS连接。hbase-connector：HBase连接、CloudTable连接。hive-connector：Hive连接。ftp-connector/sftp-connector：FTP/SFTP连接。mongodb-connector：MongoDB连接。redis-connector：Redis/DCS连接。nas-connector：NAS/SFS连接。kafka-connector：Kafka连接。dis-connector：DIS连接。elasticsearch-connector：Elasticsearch/云搜索服务连接。dli-connector：DLI连接。opentsdb-connector：CloudTable OpenTSDB连接。http-connector：HTTP/HTTPS连接，该连接暂无连接参数。thirdparty-obs-connector：七牛云KODO/腾讯云COS连接、亚马逊对象存储连接。dms-kafka-connector：DMS Kafka连接
  --links.[N].link-config-values.configs.[N].inputs.[N].name
    required    string    body    参数名
  --links.[N].link-config-values.configs.[N].inputs.[N].value
    required    object    body    参数值
  --links.[N].link-config-values.configs.[N].name
    required    string    body    配置名称：源端作业的配置名称为“fromJobConfig”。目的端作业的配置名称为“toJobConfig”,连接的配置名称固定为“linkConfig”。
  --links.[N].name
    required    string    body    连接名称
  --links.[N].creation-date
    optional    integer    body    创建连接的时间
  --links.[N].creation-user
    optional    string    body    创建连接的用户
  --links.[N].enabled
    optional    boolean    body    是否激活连接，默认为“true”
  --links.[N].id
    optional    integer    body    连接ID
  --links.[N].link-config-values.configs.[N].id
    optional    integer    body    配置ID
  --links.[N].link-config-values.configs.[N].inputs.[N].type
    optional    string    body    值类型
  --links.[N].link-config-values.configs.[N].type
    optional    string    body    配置类型
  --links.[N].link-config-values.extended-configs.name
    optional    string    body    名称
  --links.[N].link-config-values.extended-configs.value
    optional    string    body    值
  --links.[N].link-config-values.validators.[N]
    optional    array<string>    body    校验器
  --links.[N].update-date
    optional    integer    body    更新连接的时间
  --links.[N].update-user
    optional    string    body    更新连接的用户
```

## 请求示例

1. 执行 `hcloud CDM CreateLink --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CDM CreateLink --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "links": [
      {
        "connector-name": "value",
        "creation-date": 1,
        "creation-user": "value",
        "enabled": true,
        "id": 1,
        "link-config-values": {
          "configs": [
            {
              "id": 1,
              "inputs": [
                {
                  "name": "value",
                  "type": "value",
                  "value": "value"
                }
              ],
              "name": "value",
              "type": "value"
            }
          ],
          "extended-configs": {
            "name": "value",
            "value": "value"
          },
          "validators": [
            {}
          ]
        },
        "name": "value",
        "update-date": 1,
        "update-user": "value"
      }
    ]
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  },
  "query": {
    "validate": "value"
  }
}
```

```bash
hcloud CDM CreateLink --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  name
    string    连接名称
  validation-result.[N].linkConfig.[N].message
    string    错误描述
  validation-result.[N].linkConfig.[N].status
    string    ERROR,WARNING
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "name": "rdb_link",
  "validation-result": [
    {}
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "code": "Cdm.0315",
  "errCode": "Cdm.0315",
  "externalMessage": "Link name [ftp_link] already exist or created by other user.",
  "message": "Link name [ftp_link] already exist or created by other user."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "validation-result": [
    {
      "linkConfig": [
        {
          "message": "Can't connect to the database with given credentials: The authentication type 12 is not supported. Check that you have configured the pg_hba.conf file to include the client's IP address or subnet, and that it is using an authentication scheme supported by the driver.",
          "status": "ERROR"
        }
      ]
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
