# ListDiagnoseResources

获取资源信息

- 云服务：OSM（OSM）
- 接口版本：v2
- 请求方式：`POST /v2.0/servicerequest/diagnose/job/vm/resources`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    optional    string    body    项目ID
  --region
    optional    string    body    区域
```

## 请求示例

```bash
hcloud OSM ListDiagnoseResources --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    总数
  result.[N].fault
    string    ID
  result.[N].id
    string    状态
  result.[N].name
    string    名称
  result.[N].accessIPv4
    string    ip4地址
  result.[N].accessIPv6
    string    ip6地址
  result.[N].status
    string    状态
  result.[N].progress
    string    进度
  result.[N].tenantId
    string    前端id
  result.[N].userId
    string    用户id
  result.[N].metadata
    object    资源元数据
  result.[N].hostId
    string    主机id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": null,
  "total_count": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
