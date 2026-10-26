# UpdatePublicKibanaWhitelist

该接口通过修改kibana白名单，修改kibana的访问权限。

- 云服务：CSS（CSS）
- 接口版本：v1
- 请求方式：`POST /v1.0/{{project_id}}/clusters/{{cluster_id}}/publickibana/whitelist/update`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    指定修改kibana的访问权限的集群ID。
  --white_list
    required    string    body    允许kibana公网访问的白名单ip或网段，以逗号隔开，不可重复。
```

## 请求示例

```bash
hcloud CSS UpdatePublicKibanaWhitelist/v1 --cli-profile=profileName --project_id=value --cluster_id=value --white_list=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
