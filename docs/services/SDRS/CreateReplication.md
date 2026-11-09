# CreateReplication

创建复制对，并将其添加到指定的保护组中。

- 云服务：SDRS（SDRS）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/replications`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud SDRS CreateReplication --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SDRS CreateReplication --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "replication": {
      "cluster_id": "string",
      "description": "string",
      "name": "string",
      "server_group_id": "string",
      "volume_id": "string"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SDRS CreateReplication --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
