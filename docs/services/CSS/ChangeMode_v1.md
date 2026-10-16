# ChangeMode

该接口用于切换集群的安全模式。

- 云服务：CSS（CSS）
- 接口版本：v1
- 请求方式：`POST /v1.0/{{project_id}}/clusters/{{cluster_id}}/mode/change`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    指定修改的集群ID。
  --authority_enable
    required    boolean    body    是否开启安全模式。
    - true: 开启安全模式。
    - false: 关闭安全模式。
    默认为：true。
  --https_enable
    required    boolean    body    是否开启HTTPS。
    - true: 开启HTTPS。
    - false: 关闭HTTPS。
    默认为：true。
  --admin_pwd
    optional    string    body    安全模式下集群密码。
```

## 请求示例

1. 执行 `hcloud CSS ChangeMode/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CSS ChangeMode/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "admin_pwd": "value",
    "authority_enable": true,
    "https_enable": true
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud CSS ChangeMode/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
