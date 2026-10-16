# UpdateInstance

修改缓存实例的信息，可修改信息包括实例名称、描述、备份策略、维护时间窗开始和结束时间以及安全组。

- 云服务：DCS（DCS）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/instances/{{instance_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID。
  --description
    optional    string    body    实例的描述信息
    长度不超过1024的字符串。
    > \与"在json报文中属于特殊字符，如果参数值中需要显示\或者"字符，请在字符前增加转义字符\，比如\\或者\"。
  --instance_backup_policy.backup_type
    optional    string    body    备份类型。
    - auto：自动备份
    - manual：手动备份
  --instance_backup_policy.periodical_backup_plan.backup_at.[N]
    optional    array<integer>    body    每周的周几开始备份，取值1-7，1代表周一，7代表周日。
  --instance_backup_policy.periodical_backup_plan.begin_at
    optional    string    body    备份执行时间，“00:00-01:00”代表0点开始执行备份。
  --instance_backup_policy.periodical_backup_plan.period_type
    optional    string    body    备份周期类型，目前支持“weekly”。
  --instance_backup_policy.periodical_backup_plan.timezone_offset
    optional    string    body    备份的时区。取值为-1200 ~+1200之间的时区。若为空则默认使用DCS-Server节点的当前时区。
  --instance_backup_policy.save_days
    optional    integer    body    当backup_type设置为auto时，该参数为必填。
    保留天数，单位：天，取值范围：1-7。
  --maintain_begin
    optional    string    body    '维护时间窗开始时间，为UTC时间，格式为HH:mm:ss。'
    - 维护时间窗开始和结束时间必须为指定的时间段，可参考[查询维护时间窗时间段](https://support.huaweicloud.com/api-dcs/ListMaintenanceWindows.html)获取。
    - 开始时间必须为22:00:00、02:00:00、06:00:00、10:00:00、14:00:00和18:00:00。
    - 该参数不能单独为空，若该值为空，则结束时间也为空。
  --maintain_end
    optional    string    body    '维护时间窗开始时间，为UTC时间，格式为HH:mm:ss。'
    - 维护时间窗开始和结束时间必须为指定的时间段，可参考[查询维护时间窗时间段](https://support.huaweicloud.com/api-dcs/ListMaintenanceWindows.html)获取。
    - 结束时间在开始时间基础上加四个小时，即当开始时间为22:00:00时，结束时间为02:00:00。
    - 该参数不能单独为空，若该值为空，则开始时间也为空。
  --name
    optional    string    body    实例名称
    
    由英文字符开头，只能由英文字母、数字、中划线和下划线组成。
    
    创建单个实例时，名称长度为4到64位的字符串。批量创建实例时，名称长度为4到56位的字符串，且实例名称格式为“自定义名称-n”，其中n从000开始，依次递增。例如，批量创建两个实例，自定义名称为dcs_demo，则两个实例的名称为dcs_demo-000和dcs_demo-001。
  --port
    optional    integer    body    修改Redis实例的访问端口。端口范围为1~65535的任意数字。
    修改后，Redis实例的所有连接将会中断，业务需要重新连接Redis的新端口。
    只有Redis4.0和Redis5.0支持修改端口号，Redis3.0[和Memcached](tag:hc,hk,ocb,sbc,tm,ctc,cmc)实例不支持。
  --rename_commands.command
    optional    string    body    命令command
  --rename_commands.flushall
    optional    string    body    命令flushall
  --rename_commands.flushdb
    optional    string    body    命令flushdb
  --rename_commands.hgetall
    optional    string    body    命令hgetall
  --rename_commands.hscan
    optional    string    body    命令hscan
  --rename_commands.keys
    optional    string    body    命令keys
  --rename_commands.scan
    optional    string    body    命令scan
  --rename_commands.sscan
    optional    string    body    命令sscan
  --rename_commands.zscan
    optional    string    body    命令zscan
  --security_group_id
    optional    string    body    安全组ID
    
    可从虚拟私有云服务的控制台界面或者API接口查询得到。
    
    约束：只有Redis 3.0支持
```

## 请求示例

1. 执行 `hcloud DCS UpdateInstance --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DCS UpdateInstance --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "instance_backup_policy": {
      "backup_type": "value",
      "periodical_backup_plan": {
        "backup_at": [
          {}
        ],
        "begin_at": "value",
        "period_type": "value",
        "timezone_offset": "value"
      },
      "save_days": 1
    },
    "maintain_begin": "value",
    "maintain_end": "value",
    "name": "value",
    "port": 1,
    "rename_commands": {
      "command": "value",
      "flushall": "value",
      "flushdb": "value",
      "hgetall": "value",
      "hscan": "value",
      "keys": "value",
      "scan": "value",
      "sscan": "value",
      "zscan": "value"
    },
    "security_group_id": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DCS UpdateInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
