# InvokeWdrReport

获取WDR数据

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/connections/{{connection_id}}/wdr/fetch-wdr`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --connection_id
    required    string    path    连接ID
  --end_snapshot_id
    required    integer    body    WDR快照结束ID
  --start_snapshot_id
    required    integer    body    WDR快照开始ID
  --node_id
    optional    string    body    实例节点ID，实例节点的唯一标识
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DAS InvokeWdrReport --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS InvokeWdrReport --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "end_snapshot_id": 12346,
    "node_id": "node-123",
    "start_snapshot_id": 12345
  },
  "path": {
    "connection_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DAS InvokeWdrReport --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  instance_wdr
    string    实例WDR报表下载地址
  instance_wdr_name
    string    WDR报表名称
  node_wdr_list.[N].node_wdr
    string    节点WDR报表下载地址
  node_wdr_list.[N].node_name
    string    节点WDR报表名称
  wdr_status
    integer    WDR报表状态。取值范围：0（无报表）、1（生成中）、2（生成成功）、3（生成失败）
  start_snapshot_id
    integer    WDR快照开始ID
  end_snapshot_id
    integer    WDR快照结束ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
