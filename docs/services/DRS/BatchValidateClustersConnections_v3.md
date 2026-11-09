# BatchValidateClustersConnections

- 批量测试连接（集群模式）。
- 主备任务测试连接

- 云服务：DRS（DRS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/jobs/cluster/batch-connection`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型
  --jobs.[N].action
    required    string    body    需要执行的特定操作。
  --jobs.[N].job_id
    required    string    body    任务ID（集群模式 取父任务的任务ID）。
  --jobs.[N].property
    required    string    body    操作对应的参数（API参考文档-批量测试连接-集群模式-property字段数据结构说明）[字段说明参考](https://support.huaweicloud.com/api-drs/drs_03_0106.html
    dbtype参数取值：mysql, taurusha, sqlserver, postgresql, ddm, mongodb, awsdocumentdb, hwmongodb, hwpostgresql, oracle, taurus, gaussdb, kafka, mrsKafka, cassandra, dynamo, dws, gaussdbv5, gaussdbv5ha, gaussmongodb, multigaussdbv5, dmq, gaussdbt, gaussdbtha, gaussdb300, elasticsearch, db2, tidb, redis, gaussredis, rediscluster, mariadb, oceanbase, informix, gaussdbv1, gausscassandra, geminidynamo, dds, tauruslite, star-rocks, gaussdbformysqllite, taurus-postgresql, thl, opengauss, ddmforgaussdb, gaussdbmultimaster
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DRS BatchValidateClustersConnections/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS BatchValidateClustersConnections/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "jobs": [
      {
        "action": "testConnection",
        "job_id": "string",
        "property": "[{\"dbtype\":\"mongodb\",\"dbport\":0,\"ssllink\":false,\"nettype\":\"eip\",\"endpointtype\":\"so\",\"ip\":\"192.168.7.217:8635\",\"dbName\":\"admin\",\"dbuser\":\"rwuser\",\"dbpassword\":\"******\"},{\"dbtype\":\"mongodb\",\"dbport\":0,\"ssllink\":false,\"nettype\":\"eip\",\"endpointtype\":\"so\",\"ip\":\"192.168.7.72:8635\",\"dbName\":\"admin\",\"dbuser\":\"rwuser\",\"dbpassword\":\"******\"},{\"ip\":\"192.168.7.37:8635\",\"nettype\":\"eip\",\"dbtype\":\"mongodb\",\"dbport\":0,\"dbuser\":\"rwuser\",\"dbpassword\":\"******\",\"ssllink\":false,\"sslcertkey\":\"\",\"sslcertname\":\"\",\"sslcertchecksum\":\"\",\"endpointtype\":\"ls\",\"dbName\":\"admin\"}]"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DRS BatchValidateClustersConnections/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  results.[N].id
    string    **参数解释**：
    
    任务ID，用于唯一标识一个数据复制任务。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].status
    string    **参数解释**：
    
    测试结果状态。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - true：成功
    - false：失败
    
    **默认取值**：
    
    不涉及
  results.[N].error_code
    string    **参数解释**：
    
    错误码，当任务报错时返回的错误代码。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    格式为DRS.XXXXXX。
    
    **默认取值**：
    
    不涉及
  results.[N].error_msg
    string    **参数解释**：
    
    错误详细信息，当任务执行失败时返回的具体错误描述。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  results.[N].success
    boolean    **参数解释**：
    
    操作是否成功，标识测试连接操作的执行结果。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - true：操作成功
    - false：操作失败
    
    **默认取值**：
    
    不涉及
  count
    integer    **参数解释**：
    
    返回的任务信息总数，表示本次查询成功返回的任务数量，与results数组的长度一致。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "results": [
    {
      "id": "0eb704d0-5a1c-4cbd-b675-91152f06jb11",
      "status": "true"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
