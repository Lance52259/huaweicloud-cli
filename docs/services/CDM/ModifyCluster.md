# ModifyCluster

修改CDM集群配置。

- 云服务：CDM（CDM）
- 接口版本：v1
- 请求方式：`POST /v1.1/{{project_id}}/cluster/modify/{{cluster_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    required    string    header    请求语言。
  --cluster_id
    required    string    path    集群ID
  --autoOff
    optional    boolean    body    自动关机。
  --autoRemind
    optional    boolean    body    消息通知。
  --email
    optional    string    body    邮箱地址，最多填写20个，以英文逗号分隔。
  --phoneNum
    optional    string    body    手机号码，最多填写20个，以英文逗号分隔。
  --scheduleBootOff
    optional    boolean    body    定时关机。
  --scheduleBootTime
    optional    string    body    定时开机。
  --scheduleOffTime
    optional    string    body    定时关机时间。
```

## 请求示例

1. 执行 `hcloud CDM ModifyCluster --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CDM ModifyCluster --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "autoOff": true,
    "autoRemind": true,
    "email": "value",
    "phoneNum": "value",
    "scheduleBootOff": true,
    "scheduleBootTime": "value",
    "scheduleOffTime": "value"
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud CDM ModifyCluster --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
