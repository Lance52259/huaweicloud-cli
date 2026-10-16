# CommitCheckpoint

本接口用于提交Checkpoint。

- 云服务：DIS（DIS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/checkpoints`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --app_name
    required    string    body    APP的名称，用户数据消费程序的唯一标识符，需要先通过创建App接口创建。
  --checkpoint_type
    required    string    body    Checkpoint类型。
    
    - LAST_READ：在数据库中只记录序列号。
  --partition_id
    required    string    body    通道的分区标识符。
    可定义为如下两种样式：
    - shardId-0000000000
    - 0
    比如一个通道有三个分区，那么分区标识符分别为0, 1, 2，或者shardId-0000000000, shardId-0000000001, shardId-0000000002
  --sequence_number
    required    string    body    需要提交的序列号，用来记录该通道的消费检查点，需要保证该序列号处于有效范围内。
  --stream_name
    required    string    body    已创建的通道名称。
  --metadata
    optional    string    body    用户消费程序端的元数据信息。
    
    元数据信息的最大长度为1000个字符。
```

## 请求示例

1. 执行 `hcloud DIS CommitCheckpoint --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DIS CommitCheckpoint --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "app_name": "value",
    "checkpoint_type": "value",
    "metadata": "value",
    "partition_id": "value",
    "sequence_number": "value",
    "stream_name": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DIS CommitCheckpoint --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
