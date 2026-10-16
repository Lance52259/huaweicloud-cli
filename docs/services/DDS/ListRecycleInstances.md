# ListRecycleInstances

查询回收站实例列表

- 云服务：DDS（DDS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/recycle-instances`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言。
  --limit
    optional    integer    query    每页显示的数量，默认是100。
  --offset
    optional    integer    query    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询，默认为0（偏移0条数据，表示从第一条数据开始查询），必须为数字，不能为负数。
```

## 请求示例

```bash
hcloud DDS ListRecycleInstances --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    总记录数
  instances.[N].id
    string    实例ID
  instances.[N].name
    string    实例名称
  instances.[N].mode
    string    实例类型。支持集群、副本集、以及单节点。
    取值
      - Sharding
      - ReplicaSet
      - Single
  instances.[N].datastore.type
    string    数据库版本类型。取值“DDS-Community”。
  instances.[N].datastore.version
    string    数据库版本。支持3.4及以上版本。取值为“3.4”、“4.0”、“4.2”、“4.4”或“5.0”。
  instances.[N].pay_mode
    string    计费方式。
    - 取值为“0”，表示按需计费。
    - 取值为“1”，表示包年/包月计费。
  instances.[N].enterprise_project_id
    string    企业项目ID，取值为“0”，表示为default企业项目
  instances.[N].backup_id
    string    备份ID
  instances.[N].created_at
    string    创建时间
  instances.[N].deleted_at
    string    删除时间
  instances.[N].retained_until
    string    保留截止时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "instances": [
    {
      "backup_id": "bf9ee62a7f7044c583c6765c916c36edbr02",
      "created_at": "2022-01-01T10:00:00",
      "datastore": {
        "type": "DDS-Community",
        "version": "4.0"
      },
      "deleted_at": "2022-02-01T10:00:00",
      "enterprise_project_id": "0",
      "id": "07fc12a8e0e94df7a3fcf53d0b5e1605in02",
      "mode": "ReplicaSet",
      "name": "test1",
      "pay_mode": "0",
      "retained_until": "2017-01-01T10:00:00"
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
