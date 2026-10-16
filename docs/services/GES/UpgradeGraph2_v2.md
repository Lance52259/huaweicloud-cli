# UpgradeGraph2

升级图。图引擎服务会定期升级版本，用户可根据需要升级图。

- 云服务：GES（GES）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/graphs/{{graph_id}}/upgrade`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --graph_id
    required    string    path    图ID。
  --upgrade_version
    required    string    body    升级到的版本，必须大于当前图版本。
  --force_upgrade
    optional    boolean    body    是否强制升级。取值为true或false，默认为false。
    
    - true：强制升级，会中断升级时已经在处理的任务，比如运行算法长任务，可能会造成少量请求失败。
    - false：非强制升级，会等待已经运行的业务，升级过程可能较慢。
```

## 请求示例

```bash
hcloud GES UpgradeGraph2/v2 --cli-profile=profileName --project_id=value --graph_id=value --upgrade_version=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    执行该异步任务的jobId。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "f99f60f1-bba6-4cde-bd1a-ff4bdd1fd500000168232"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "GES.8011",
  "error_msg": "graph [demo] is not found"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
