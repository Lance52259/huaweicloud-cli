# ListSecurityDlfDataWareHouses

查询数据开发细粒度连接列表（全量）

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/security/fgac/dlf/datawarehouses`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    DataArts Studio工作空间ID
  --limit
    optional    integer    query    limit
  --offset
    optional    integer    query    offset
```

## 请求示例

```bash
hcloud DataArtsStudio ListSecurityDlfDataWareHouses --cli-profile=profileName --project_id=value --workspace=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  dw_lists.[N].dw_id
    string    数据连接ID
  dw_lists.[N].dw_name
    string    数据连接名称
  dw_lists.[N].dw_type
    string    数据连接类型：
      * HIVE数据源
      * DWS数据源
      * SPARK数据源
  dw_lists.[N].dw_config.fgac_flag
    boolean    是否开启细粒度认证,true表示开启细粒度认证,false表示关闭细粒度认证。
  dw_lists.[N].dw_config.fgac_type
    string    细粒度认证类型，开启细粒度认证时才生效。"0"表示开发态细粒度认证，支持数据开发细粒度脚本运行、作业测试运行，"1"表示调度态细粒度认证，支持数据开发细粒度脚本运行、作业测试运行、作业执行调度。
  dw_lists.[N].dw_config.fgac_conn_status
    string    数据源连通性测试状态：
      * UNKNOWN - 连通性未测试
      * TESTING - 连通性测试中
      * SUCCESS - 连通性测试成功
      * FAILED - 连通性测试失败
  dw_lists.[N].dw_config.fgac_conn_test_time
    integer    最近一次连通性测试时间
  dw_lists.[N].dw_config.fgac_conn_test_error
    string    联通性测试失败信息，如果连通性测试成功或者未测试联通性，失败信息为空字符串
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "dw_lists": [
    {
      "dw_config": {
        "fgac_conn_status": "SUCCESS",
        "fgac_conn_test_error": "",
        "fgac_conn_test_time": 1709175082675,
        "fgac_flag": false,
        "fgac_type": "0"
      },
      "dw_id": "7c8a2d85d917492bb3195377cd9c36be",
      "dw_name": "hive",
      "dw_type": "HIVE"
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
