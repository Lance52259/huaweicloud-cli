# ShowGateWay

查询云储存网关详情。

- 云服务：CSG（CSG）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/gateway/{{gateway_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --gateway_id
    required    string    path    云储存网关ID
```

## 请求示例

```bash
hcloud CSG ShowGateWay --cli-profile=profileName --project_id=value --gateway_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    云储存网关ID
  domainId
    string    云储存网关所属domainId
  projectId
    string    云储存网关所属账号ID
  name
    string    云储存网关名称
  type
    string    云储存网关类型，如：FILE
  platform
    string    云储存网关所属平台
  ip
    string    云储存网关IP
  status
    string    云储存网关的部署状态
  version
    string    云储存网关的版本
  ntp
    string    云储存网关的NTP地址
  dns
    string    云储存网关的DNS地址
  createTime
    string    云储存网关创建时间
  updateTime
    string    云储存网关更新时间
  cacheDisk
    string    云储存网关的缓存盘名称
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "gateway": {
    "cacheDisk": "disk1",
    "createTime": "1552289620617",
    "dns": "8.8.1.1",
    "domainId": "6a63a18b8bab40ffb71",
    "id": "gw-1234abcd",
    "ip": "193.168.10.10",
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
    "status": "INACTIVE",
    "type": "FILE",
    "updateTime": "1552289620617",
    "version": "1.0.0"
  },
  "requestId": "6a63a18b8bab40ffb71ebd9cb80d0085"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
