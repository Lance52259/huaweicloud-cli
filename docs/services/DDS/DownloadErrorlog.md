# DownloadErrorlog

获取错误日志下载链接。

- 云服务：DDS（DDS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/errorlog-download`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID，可以调用“查询实例列表和详情”接口获取。如果未申请实例，可以调用“创建实例”接口创建。
  --file_name_list.[N]
    optional    array<string>    body    - 需要下载的文件的文件名列表。
  --node_id_list.[N]
    optional    array<string>    body    节点ID列表，取空值，表示查询实例下所有允许查询的节点。使用请参考《DDS API参考》的“查询实例列表和详情”响应消息表“nodes 数据结构说明”的“id”。允许查询的节点如下：
    - 集群下面的mongos、shard、config节点
    - 副本集、单节点下面的所有节点
```

## 请求示例

1. 执行 `hcloud DDS DownloadErrorlog --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DDS DownloadErrorlog --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "file_name_list": [
      {}
    ],
    "node_id_list": [
      {}
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DDS DownloadErrorlog --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  list.[N].node_name
    string    节点名称。
  list.[N].file_name
    string    生成的下载文件名。
  list.[N].status
    string    当前链接的生成状态。
    - SUCCESS，表示下载链接已经生成完成。
    - EXPORTING，表示正在生成文件，准备下载链接。
    - FAILED，表示存在日志文件准备失败。
  list.[N].file_size
    string    文件大小，单位为 KB。
  list.[N].file_link
    string    下载链接。注意：下载链接在更新时间的 15分钟内有效，超出时间会重新获取。
  list.[N].update_at
    integer    更新时间。
  status
    string    错误日志下载链接生成状态。
    - FINISH，表示下载链接已经生成完成。
    - CREATING，表示正在生成文件，准备下载链接。
    - FAILED，表示存在日志文件准备失败。
  count
    integer    错误日志链接数量。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "list": [
    {
      "file_link": "https://rdsbucket.opxxx.svc.rds.xxxxx.cnxianhz1.ur.obs.cn-xianhz-1.myhuaweicloud.com:443/054bc9c1f680d55c1f36c006e5a9f67b_errorlog_download_20200515080614589?AWSAccessKeyId=1BQ38TBCQHAVQXBUMUTC\u0026Expires=1589530200\u0026response-cache-control=no-cache%2Cno-store\u0026Signature=Fgi4%2BLOJ9frAXyOkz5hRoW5O%2BUM%3D",
      "file_name": "054bc9c1f680d55c1f36c006e5a9f67b_errorlog_download_20200515080614589",
      "file_size": "0",
      "node_name": "node_1",
      "status": "SUCCESS",
      "update_at": 1589529991385
    }
  ],
  "status": "FINISH"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
