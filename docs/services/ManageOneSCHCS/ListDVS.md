# ListDVS

查询所有分布式交换机列表。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/orchestration/v3.0/fcvpc/dvswitchs`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneSCHCS ListDVS --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ListDVS --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "query": {
    "cloud_infra_id": "value",
    "name": "value",
    "type": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneSCHCS ListDVS --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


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
