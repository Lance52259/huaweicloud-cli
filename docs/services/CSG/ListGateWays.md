# ListGateWays

查询云储存网关列表。

- 云服务：CSG（CSG）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/gateway`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --name
    optional    array    query    根据云储存网关名称查询（精确）
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CSG ListGateWays --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CSG ListGateWays --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "name": [
      "value1"
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CSG ListGateWays --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  requestId
    string    requestId
  total
    integer    云储存网关总数
  gateways.[N].id
    string    云储存网关ID
  gateways.[N].domainId
    string    云储存网关所属domainId
  gateways.[N].projectId
    string    云储存网关所属账号ID
  gateways.[N].name
    string    云储存网关名称
  gateways.[N].type
    string    云储存网关类型，如：FILE
  gateways.[N].platform
    string    云储存网关所属平台
  gateways.[N].ip
    string    云储存网关IP
  gateways.[N].status
    string    云储存网关的部署状态
  gateways.[N].version
    string    云储存网关的版本
  gateways.[N].ntp
    string    云储存网关的NTP地址
  gateways.[N].dns
    string    云储存网关的DNS地址
  gateways.[N].createTime
    string    云储存网关创建时间
  gateways.[N].updateTime
    string    云储存网关更新时间
  gateways.[N].cacheDisk
    string    云储存网关的缓存盘名称
```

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
