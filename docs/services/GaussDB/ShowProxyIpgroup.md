# ShowProxyIpgroup

查询代理实例访问控制

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/proxy/{{proxy_id}}/ipgroup`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言。
  --instance_id
    required    string    path    实例ID，严格匹配UUID规则。
  --proxy_id
    required    string    path    数据库代理ID，严格匹配UUID规则。
```

## 请求示例

```bash
hcloud GaussDB ShowProxyIpgroup --cli-profile=profileName --project_id=value --instance_id=value --proxy_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  enable_ip_group
    boolean    允许访问控制或者不允许 true | false。
  type
    string    白名单或者黑名单 'white' | 'black'
  ip_group.id
    string    ipGroup的id
  ip_group.name
    string    ipGroup的名称
  ip_group.ip_list.[N].ip
    string    ip或者网段
  ip_group.ip_list.[N].description
    string    ip的描述
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "enable_ip_group": false,
  "ip_group": [
    {
      "id": "a4217ac4-12cd-4fb3-acfc-db4a4a1896ea",
      "ip_group": [
        {
          "description": "proxy ipgroup",
          "ip": "192.127.0.1"
        },
        {
          "description": "proxy ipgroup",
          "ip": "192.127.0.2"
        }
      ],
      "name": "PROXY-8c72c1b6985f414da0cfbc76ad7effc1po01_elbIpGroup"
    }
  ],
  "type": "black"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
