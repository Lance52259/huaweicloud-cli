# ListPolicy

查询策略列表

- 云服务：AAD（AAD）
- 接口版本：v1
- 请求方式：`GET /v1/cnad/policies`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --limit
    optional    integer    query    每页显示的条目数量,默认值:2000
  --offset
    optional    integer    query    开始查询的偏移量,默认值:0
  --policy_name
    optional    string    query    策略名
```

## 请求示例

```bash
hcloud AAD ListPolicy/v1 --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    总数
  items.[N].id
    string    id
  items.[N].package_id
    string    实例id
  items.[N].package_name
    string    实例名
  items.[N].name
    string    策略名
  items.[N].description
    string    描述
  items.[N].region
    string    所属region的id
  items.[N].clean_threshold
    integer    清洗阈值
  items.[N].num_protected_ip
    integer    防护ip数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "items": [
    {
      "clean_threshold": 120,
      "id": "798d8975-f7cf-490f-b990-747ebaf41248",
      "name": "sadf",
      "num_protected_ip": 0,
      "package_id": "09b5ae8e-ae05-49ff-80fc-8bdf68c16499",
      "package_name": "测试",
      "region": "cn-north-4"
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
