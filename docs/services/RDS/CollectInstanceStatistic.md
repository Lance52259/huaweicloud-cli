# CollectInstanceStatistic

总览页面实例统计

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/statistic`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言。默认en-us。
  --engine
    optional    string    query    引擎类型
```

## 请求示例

```bash
hcloud RDS CollectInstanceStatistic --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  abnormal_num
    integer    异常实例数
  disk_full_num
    integer    磁盘不足实例数
  frozen_num
    integer    冻结实例数
  normal_num
    integer    运行中实例数
  total_num
    integer    实例总数
  wait_reboot_num
    integer    等待重启实例数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "abnormal_num": 0,
  "disk_full_num": 0,
  "frozen_num": 0,
  "normal_num": 0,
  "total_num": 0,
  "wait_reboot_num": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
