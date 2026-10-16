# ListGateWays

查询云储存网关列表。

- 云服务：CSG（CSG）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/gateway`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --name.[N]
    optional    array<string>    query    根据云储存网关名称查询（精确）
```

## 请求示例

1. 执行 `hcloud CSG ListGateWays --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CSG ListGateWays --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "name.[N]": [
      "value1"
    ]
  }
}
```

```bash
hcloud CSG ListGateWays --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "gateways": [
    {
      "cacheDisk": "disk1",
      "createTime": "1552289620617",
      "dns": "8.8.1.1",
      "domainId": "6a63a18b8bab40ffb71",
      "id": "gw-1234abcd",
      "ip": "192.168.10.10",
      "name": "myGateway",
      "ntp": "cn.pool.ntp.org",
      "params": {
        "applyFsyncDelay": 0,
        "applyJournalInterval": 0,
        "bandWidthLimit": 0,
        "cacheCheckInterval": 0,
        "cacheCleanupRatio": 90,
        "cacheKeepRatio": 80,
        "enableDeleteShareFile": 0,
        "transferThreadNum": 30
      },
      "platform": "Vmware ESXi6.0",
      "projectId": "project01",
      "shareNum": 1,
      "status": "INAVTIVE",
      "type": "FILE",
      "updateTime": "1552289620617",
      "version": "en-us"
    }
  ],
  "requestId": "6a63a18b8bab40ffb71ebd9cb80d0085",
  "total": 1
}
```

## 常见错误码

该云服务暂无内置错误码数据。
