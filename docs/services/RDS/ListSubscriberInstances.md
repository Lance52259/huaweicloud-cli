# ListSubscriberInstances

查询可配置为当前实例订阅服务器的实例列表

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/replication/subscribers`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言。默认en-us。
  --instance_id
    required    string    path    实例ID
  --limit
    optional    integer    query    查询记录数。默认为10，不能为负数，最小值为1，最大值为100。
  --offset
    optional    integer    query    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询，默认为0（偏移0条数据，表示从第一条数据开始查询），必须为数字，不能为负数。
  --subscriber_instance_id
    optional    string    query    订阅实例ID
  --subscriber_instance_name
    optional    string    query    订阅实例名
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud RDS ListSubscriberInstances --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS ListSubscriberInstances --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "subscriber_instance_id": "value",
    "subscriber_instance_name": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud RDS ListSubscriberInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "instances": [
    {
      "data_vip": "172.168.11.22",
      "instance_id": "1aa833000a124455a6801e83cca37e6ein04",
      "instance_name": "rds-instance-0101"
    },
    {
      "data_vip": "172.168.11.41",
      "instance_id": "ce39f2fc82cb414bb0840a1f2543cda7in04",
      "instance_name": "rds-instance-0102"
    }
  ],
  "total_count": 2
}
```
### 错误响应示例（HTTP default）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例名称已存在。"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
