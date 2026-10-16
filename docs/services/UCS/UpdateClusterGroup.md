# UpdateClusterGroup

更新集群所属的容器舰队description信息；需要用户对相应容器舰队有更新权限

- 云服务：UCS（UCS）
- 接口版本：v1
- 请求方式：`PUT /v1/clustergroups/{{clustergroupid}}/description`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --clustergroupid
    required    string    path    容器舰队ID
  --description
    required    string    body    容器舰队描述信息
```

## 请求示例

```bash
hcloud UCS UpdateClusterGroup --cli-profile=profileName --clustergroupid=value --description=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    object    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
