# DeleteAutoLaunchGroup

删除指定的智能购买组

- 云服务：CMS（CMS）
- 接口版本：v1
- 请求方式：`DELETE /v2/{{domain_id}}/auto-launch-groups/{{auto_launch_group_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --auto_launch_group_id
    required    string    path    智能购买组ID
  --domain_id
    required    string    path    租户域ID
  --delete_instances
    optional    string    body    删除智能购买组时组内实例的中断行为。枚举值
    terminate：释放，由delete_publicip和delete_volume决定是否释放弹性公网IP和磁盘
    noTermination：不释放，弹性公网IP和磁盘也不释放
    默认值：terminate
```

## 请求示例

```bash
hcloud CMS DeleteAutoLaunchGroup --cli-profile=profileName --auto_launch_group_id=value --domain_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  error_code
    integer    错误码
    请求失败时，响应体中包含错误码
    请求成功时，不在响应消息体中包含错误码
  error_msg
    string    错误描述
    请求失败时，响应体中包含错误描述
    请求成功时，不在响应消息体中包含错误描述
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
