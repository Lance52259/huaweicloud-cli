# CreateConnector

开启Smart Connect，提交创建Smart Connect节点任务。

[**当前通过调用API，只支持按需实例创建Smart Connect节点。**](tag:hws,hws_hk,g42,hk_g42,ctc,cmcc)

- 云服务：Kafka（Kafka）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/instances/{{instance_id}}/connector`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID。
  --node_cnt
    optional    integer    body    Smart Connect节点数量。不能小于2个。
    如果不填，默认是2个。
  --spec_code
    optional    string    body    转储节点规格编码。仅老规格实例需要填写。
  --specification
    optional    string    body    部署Smart Connect的规格，基准带宽，表示单位时间内传送的最大数据量。请保持和当前实例规格一致。[仅老规格实例需要填写。
    取值范围：
      - 100MB
      - 300MB
      - 600MB
      - 1200MB](tag:hws,hws_hk,g42,hk_g42,ctc)
```

## 请求示例

1. 执行 `hcloud Kafka CreateConnector --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Kafka CreateConnector --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "node_cnt": 1,
    "spec_code": "value",
    "specification": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud Kafka CreateConnector --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    任务ID。
  connector_id
    string    实例转储ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "connector_id": "55b78880-9077-4c74-ad5a-6868555f76a4",
  "job_id": "7c3ec20c-11de-4df9-acc0-7ef1dea25dfe"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
