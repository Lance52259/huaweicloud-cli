# CreateReplication

创建复制对，并将其添加到指定的保护组中。

- 云服务：SDRS（SDRS）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/replications`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --replication.name
    required    string    body    指定复制对的名称，最大支持长度为64个字节。只包含中文字符、英文字母（a～ｚ、Ａ～Ｚ）、数字（０~９）、小数点（．）、下划线（_）、中划线（-）。
  --replication.server_group_id
    required    string    body    保护组的ID。
  --replication.volume_id
    required    string    body    生产站点卷的ID。
  --replication.cluster_id
    optional    string    body    专属分布式存储池ID。
  --replication.description
    optional    string    body    指定复制对的描述，最大支持长度为64个字节，不能包含左尖括号（<）或右尖括号（>）。
```

## 请求示例

1. 执行 `hcloud SDRS CreateReplication --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SDRS CreateReplication --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "replication": {
      "cluster_id": "value",
      "description": "value",
      "name": "value",
      "server_group_id": "value",
      "volume_id": "value"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud SDRS CreateReplication --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    成功返回jobId信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "0000000011db92d36662db9d20df32ch"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
