# ListScreenRecordsTrafficLimitConfig

查询站点录屏限速配置。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/screen-records/traffic-limit/configurations`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    用于分页查询，返回录屏记录数量的限制。默认100。范围0~1000。
  --offset
    optional    integer    query    用于分页查询，查询的起始记录序号，从0开始。
  --site_id
    optional    string    query    站点ID。
```

## 请求示例

```bash
hcloud Workspace ListScreenRecordsTrafficLimitConfig --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    总数。
  configs.[N].site_id
    string    站点ID。
  configs.[N].traffic_limit
    integer    录屏限速。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "configs": [
    {
      "site_id": "8ac225c2781f230a01781f29b2e7xxxx",
      "traffic_limit": 100
    }
  ],
  "total_count": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
