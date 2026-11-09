# UpdateAlterKibana

该接口用于修改Kibana公网带宽。

- 云服务：CSS（CSS）
- 接口版本：v1
- 请求方式：`POST /v1.0/{{project_id}}/clusters/{{cluster_id}}/publickibana/bandwidth`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    指定待修改kibana公网带宽的集群ID。
  --band_width.size
    required    integer    body    修改后的带宽大小。
  --is_auto_pay
    optional    integer    body    -
```

## 请求示例

```bash
hcloud CSS UpdateAlterKibana/v1 --cli-profile=profileName --project_id=value --cluster_id=value --band_width.size=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
