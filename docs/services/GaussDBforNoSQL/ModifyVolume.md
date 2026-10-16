# ModifyVolume

变更实例的存储容量大小

- 云服务：GaussDBforNoSQL（GaussDBforNoSQL）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/instances/{{instance_id}}/volume`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID。
  --size
    required    integer    body    待变更到的磁盘容量。单位GB，取值为整数。
    扩容场景下，必须大于当前磁盘容量。
    缩容场景下，必须大于已用量的125%，向上取整。
    磁盘容量的上下限与所选引擎类型以及规格相关。
      - [GeminiDB Cassandra请参见[数据库实例规格](https://support.huaweicloud.com/cassandraug-nosql/nosql_05_0017.html)。](tag:hc)
      - [GeminiDB Cassandra请参见[数据库实例规格。](https://support.huaweicloud.com/intl/zh-cn/cassandraug-nosql/nosql_05_0017.html)](tag:hk)
      - [GeminiDB Redis请参见[数据库实例规格。](https://support.huaweicloud.com/redisug-nosql/nosql_05_0059.html)](tag:hc)
      - [GeminiDB Redis请参见[数据库实例规格。](https://support.huaweicloud.com/intl/zh-cn/redisug-nosql/nosql_05_0059.html)](tag:hk)
  --is_auto_pay
    optional    boolean    body    扩容包年包月实例存储容量时可指定，表示是否自动从账户中支付，此字段不影响自动续订的支付方式。
      - true，表示自动从账户中支付。
      - false，表示手动从账户中支付，默认为该方式。
```

## 请求示例

```bash
hcloud GaussDBforNoSQL ModifyVolume --cli-profile=profileName --project_id=value --instance_id=value --size=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  job_id
    string    任务ID，仅按需实例时会返回该参数。
  order_id
    string    订单ID，仅变更包年包月实例存储容量时返回该参数。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
