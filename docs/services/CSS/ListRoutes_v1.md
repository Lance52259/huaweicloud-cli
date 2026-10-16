# ListRoutes

该接口用于获取集群路由。

- 云服务：CSS（CSS）
- 接口版本：v1
- 请求方式：`GET /v1.0/{{project_id}}/clusters/{{cluster_id}}/route`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    指定待操作的集群ID。
```

## 请求示例

```bash
hcloud CSS ListRoutes/v1 --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  routeResps.[N].ipAddress
    string    ip地址。
  routeResps.[N].ipNetMask
    string    子网掩码。
  routeResps.[N].updateAt
    string    更新时间。
  totalSize
    integer    路由总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "routeResps": [
    {
      "ipAddress": "1.2.3.65",
      "ipNetMask": "255.255.255.255",
      "updateAt": "2023-07-17T08:09:20"
    },
    {
      "ipAddress": "1.1.1.1",
      "ipNetMask": "255.255.255.255",
      "updateAt": "2023-07-17T08:08:50"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
