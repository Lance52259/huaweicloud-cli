# ShowLoadbalancerTags

查询指定负载均衡器的所有标签信息

- 云服务：ELB（ELB）
- 接口版本：v2
- 请求方式：`GET /v2.0/{{project_id}}/loadbalancers/{{loadbalancer_id}}/tags`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --loadbalancer_id
    required    string    path    负载均衡器所在的项目id
```

## 请求示例

```bash
hcloud ELB ShowLoadbalancerTags/v2 --cli-profile=profileName --project_id=value --loadbalancer_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  tags.[N].key
    string    键。最大长度36个unicode字符。 key不能为空。
    搜索时不对此参数做校验
    不能包含非打印字符"="，“*”，“<”，“>”，“\”，“,”，"|"，“/”。
  tags.[N].value
    string    值列表。每个值最大长度255个unicode字符，如果values为空列表，则表示any_value。value之间为或的关系。不能包含非打印字符"="，“*”，“<”，“>”，“\”，“,”，"|"，“/”。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "tags": [
    {
      "key": "key1",
      "value": "value1"
    },
    {
      "key": "key2",
      "value": "value3"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
