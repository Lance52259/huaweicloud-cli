# ListNas

查询北向NA信息列表

- 云服务：IoTEdge（IoTEdge）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/nas`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    每页记录数，取值范围为非负整数，默认值为10
  --name
    optional    string    query    NA名称搜索关键字
  --offset
    optional    integer    query    查询的起始位置，取值范围为非负整数，默认为0
```

## 请求示例

```bash
hcloud IoTEdge ListNas/v2 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  nas.[N].na_id
    string    NA系统ID，提供给其他系统访问的唯一标识
  nas.[N].name
    string    NA系统名称
  nas.[N].description
    string    北向NA系统描述
  nas.[N].endpoint
    string    访问URL地址
  nas.[N].create_time
    string    创建时间
  nas.[N].update_time
    string    更新时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "nas": [
    {
      "create_time": "2020-05-28T11:31:29.740Z",
      "description": "这是一个北向NA",
      "endpoint": "https://068b72f3b75444dda67cc6e2286a4c20.apic.cn-south-1.huaweicloudapis.com",
      "na_id": "na_id_1",
      "name": "北向NA系统1",
      "update_time": "2020-05-28T11:31:29.740Z"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
