# EnableFederation

启用容器舰队联邦

- 云服务：UCS（UCS）
- 接口版本：v1
- 请求方式：`POST /v1/clustergroups/{{clustergroupid}}/federations`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --clustergroupid
    required    string    path    容器舰队id
  --retryjoinall
    optional    boolean    query    是否重试集群加入联邦
```

## 请求示例

```bash
hcloud UCS EnableFederation --cli-profile=profileName --clustergroupid=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  
    object    -
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
