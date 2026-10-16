# ListJdbcDrivers

查询驱动文件列表。

- 云服务：DRS（DRS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/jdbc-drivers`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。
  --limit
    optional    integer    query    每页显示的条目数量。默认为10
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询， offset 大于等于 0。默认为0
```

## 请求示例

```bash
hcloud DRS ListJdbcDrivers/v5 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    驱动文件总数。
  items.[N].driver_name
    string    文件名称。
  items.[N].last_modified
    string    最后修改时间。
  items.[N].size
    integer    文件大小，单位：byte
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 10,
  "items": [
    {
      "driver_name": "db2jcc_xxxxx.jar",
      "last_modified": "2020-09-01T18:50:20Z",
      "size": 102400000
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
