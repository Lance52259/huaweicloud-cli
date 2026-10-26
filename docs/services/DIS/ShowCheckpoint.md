# ShowCheckpoint

本接口用于查询Checkpoint详情。

- 云服务：DIS（DIS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/checkpoints`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --app_name
    required    string    query    该Checkpoint关联App名称。
  --checkpoint_type
    required    string    query    Checkpoint类型。
    
    - LAST_READ：在数据库中只记录序列号。
  --partition_id
    required    string    query    该Checkpoint所属的通道分区标识符。
    
    可定义为如下两种样式：
    
    - shardId-0000000000
    - 0
    
    比如一个通道有三个分区，那么分区标识符分别为0, 1, 2，或者shardId-0000000000, shardId-0000000001, shardId-0000000002
  --stream_name
    required    string    query    该Checkpoint所属的通道名称。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DIS ShowCheckpoint --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DIS ShowCheckpoint --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "app_name": "value",
    "checkpoint_type": "value",
    "partition_id": "value",
    "stream_name": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DIS ShowCheckpoint --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 204）字段：

```text
  sequence_number
    string    序列号，用来记录该通道的消费检查点。
  metadata
    string    用户消费程序端的元数据信息。
```

## 输出示例

### 成功响应示例（HTTP 204）

```json
{
  "metadata": "",
  "sequence_number": "newstram"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
