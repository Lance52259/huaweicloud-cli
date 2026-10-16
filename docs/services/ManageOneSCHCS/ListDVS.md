# ListDVS

查询所有分布式交换机列表。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/orchestration/v3.0/fcvpc/dvswitchs`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    语言信息。
  --cloud_infra_id
    required    string    query    云资源池ID。
  --name
    optional    string    query    分布式交换机名称。支持模糊查询，不区分大小写，值不能为null或""。
  --type
    optional    string    query    类型。0 普通模式，2 SRIOV直通模式，4 用户态交换模式
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ListDVS --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ListDVS --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "cloud_infra_id": "value",
    "name": "value",
    "type": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ListDVS --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "dvSwitchs": [
    {
      "description": "string",
      "is_igmp_snooping": true,
      "is_support_igmp": true,
      "mtu": 0,
      "name": "string",
      "port_group_num": 0,
      "qos_type": 0,
      "type": 0,
      "uri": "string",
      "urn": "string"
    }
  ]
}
```

## 常见错误码

该云服务暂无内置错误码数据。
