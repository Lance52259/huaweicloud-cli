# BatchUpdateSecurityDlfDataWareHouses

批量更新数据开发连接细粒度认证状态

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/security/fgac/dlf/datawarehouses`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    DataArts Studio工作空间ID
  --fgac_ids.[N].dw_id
    optional    string    body    数据连接id
  --fgac_ids.[N].fgac_flag
    optional    boolean    body    是否开启细粒度认证,true表示开启细粒度认证,false表示关闭细粒度认证。
  --fgac_ids.[N].fgac_type
    optional    string    body    细粒度认证类型，开启细粒度认证时才生效。"0"表示开发态细粒度认证，支持数据开发细粒度脚本运行、作业测试运行，"1"表示调度态细粒度认证，支持数据开发细粒度脚本运行、作业测试运行、作业执行调度。
```

## 请求示例

1. 执行 `hcloud DataArtsStudio BatchUpdateSecurityDlfDataWareHouses --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio BatchUpdateSecurityDlfDataWareHouses --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "fgac_ids": [
      {
        "dw_id": "value",
        "fgac_flag": true,
        "fgac_type": "value"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DataArtsStudio BatchUpdateSecurityDlfDataWareHouses --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  results.[N].id
    string    数据连接id
  results.[N].status
    boolean    是否更新成功,true表示更新成功,false表示更新失败。
  results.[N].error_msg
    string    细粒度认证更新错误信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "results": [
    {
      "error_msg": "",
      "id": "7c8a2d85d917492bb3195377cd9c36be",
      "status": true
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLS.1000",
  "error_msg": "process failed"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
