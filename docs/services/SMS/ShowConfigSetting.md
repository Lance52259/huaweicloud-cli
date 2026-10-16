# ShowConfigSetting

使用该接口查询指定任务的指定配置类型的配置信息

- 云服务：SMS（SMS）
- 接口版本：v3
- 请求方式：`GET /v3/tasks/{{task_id}}/configuration-setting`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --task_id
    required    string    path    任务id
  --config_key
    optional    string    query    具体请求配置项
```

## 请求示例

```bash
hcloud SMS ShowConfigSetting --cli-profile=profileName --task_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_id
    string    任务ID
  migrate_type
    string    迁移类型
    WINDOWS_MIGRATE_BLOCK: windows块级迁移
    LINUX_MIGRATE_FILE: linux文件级迁移
    LINUX_MIGRATE_BLOCK: linux块级迁移
  configurations.[N].config_key
    string    配置类型
    MIGRATE_EXCLUDE_DIR: 迁移时设定的不迁移目录
    SYNC_EXCLUDE_DIR: 同步时设定的不同步目录
    ONLY_SYNC_DIR: 同步时设定的同步目录
    CONSISTENCY_DIR: 一致性校验的目录
    CONSISTENCY_DIR_ILLEGAL: 一致性校验后非法目录
    LINUX_BLOCK_COMPRESS_THREAD_NUM: linux块迁移压缩线程个数
    MIGRATE_DST_IP: 迁移目的ip
    LINUX_BLOCK_CACHE_SIZE: linux块迁移缓存大小
    LINUX_CPU_LIMIT: linux的cpu限制
    LINUX_MEM_LIMIT: linux的内存限制
    LINUX_IO_LIMIT: linux的IO限制
    NUM_PROCESS_MIGRATE: 迁移进程数
    NUM_PROCESS_SYNC: 同步进程数
    CONSISTENCY_RECHECK: 一致性校验再检
    CONSISTENCY_MODE: 一致性校验模式
    DYNAMIC_PORT: 动态端口
    INSTALL_PWD_AGENT: 是否安装密码重置插件，取值"true"表示安装，默认为"true"
  configurations.[N].config_value
    string    具体配置参数字段，保存于数据库，最终在agent端进行解析
  configurations.[N].config_status
    string    描述配置状态的保留字段
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "configurations": [
    {
      "config_key": "MIGRATE_EXCLUDE_PATH",
      "config_status": "",
      "config_value": "/test"
    }
  ],
  "migrate_type": "LINUX_FILE_MIGRATE",
  "task_id": "0867ef5f3xxxxxxxxxxxxxxx"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "details": [
    {
      "error_code": "SMS.9004",
      "error_msg": "You do not have permission to perform action XXX on resource XXX."
    }
  ],
  "encoded_authorization_message": "XXXXXX",
  "error_code": "SMS.9004",
  "error_msg": "The current account does not have the permission to execute policy. You do not have permission to perform action XXX on resource XXX.",
  "error_param": [
    "You do not have permission to perform action XXX on resource XXX."
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
