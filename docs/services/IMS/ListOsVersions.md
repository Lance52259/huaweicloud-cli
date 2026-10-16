# ListOsVersions

查询当前区域弹性云服务器的OS兼容性列表。

- 云服务：IMS（IMS）
- 接口版本：v2
- 请求方式：`GET /v1/cloudimages/os_version`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --tag
    optional    string    query    OS的标签。
    根据标签值可以过滤查询指定特性的OS信息。
    取值范围：
    bms：表示该镜像支持BMS的os_version列表。
    uefi：支持UEFI启动方式的os_version列表。
    arm：显示基于arm架构的os_version列表。
    x86：显示基于x86架构的os_version列表。不带tag查询条件则默认查询当前region支持的所有的OS列表。
```

## 请求示例

```bash
hcloud IMS ListOsVersions --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].platform
    string    操作系统的平台值，如RedHat等
  [N].version_list.[N].platform
    string    操作系统的平台值
  [N].version_list.[N].os_version_key
    string    os_version的key值，和os_version值相同
  [N].version_list.[N].os_version
    string    操作系统的版本
  [N].version_list.[N].os_bit
    integer    操作系统的位数
  [N].version_list.[N].os_type
    string    操作系统的类型，Linux或Windows
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "platform": "SUSE",
    "version_list": [
      {
        "os_bit": 64,
        "os_type": "Linux",
        "os_version": "SUSE Linux Enterprise Server 15 64bit",
        "os_version_key": "SUSE Linux Enterprise Server 15 64bit",
        "platform": "SUSE"
      },
      {
        "os_bit": 64,
        "os_type": "Linux",
        "os_version": "SUSE Linux Enterprise Server 12 SP3 64bit",
        "os_version_key": "SUSE Linux Enterprise Server 12 SP3 64bit",
        "platform": "SUSE"
      },
      {
        "os_bit": 64,
        "os_type": "Linux",
        "os_version": "SUSE Linux Enterprise Server 12 SP2 64bit",
        "os_version_key": "SUSE Linux Enterprise Server 12 SP2 64bit",
        "platform": "SUSE"
      },
      {
        "os_bit": 64,
        "os_type": "Linux",
        "os_version": "SUSE Linux Enterprise Server 12 SP1 64bit",
        "os_version_key": "SUSE Linux Enterprise Server 12 SP1 64bit",
        "platform": "SUSE"
      },
      {
        "os_bit": 64,
        "os_type": "Linux",
        "os_version": "SUSE Linux Enterprise Server 11 SP4 64bit",
        "os_version_key": "SUSE Linux Enterprise Server 11 SP4 64bit",
        "platform": "SUSE"
      },
      {
        "os_bit": 64,
        "os_type": "Linux",
        "os_version": "SUSE Linux Enterprise Server 11 SP3 64bit",
        "os_version_key": "SUSE Linux Enterprise Server 11 SP3 64bit",
        "platform": "SUSE"
      },
      {
        "os_bit": 32,
        "os_type": "Linux",
        "os_version": "SUSE Linux Enterprise Server 11 SP3 32bit",
        "os_version_key": "SUSE Linux Enterprise Server 11 SP3 32bit",
        "platform": "SUSE"
      }
    ]
  },
  {
    "platform": "Other",
    "version_list": [
      {
        "os_bit": 32,
        "os_type": "Linux",
        "os_version": "Other(32 bit)",
        "os_version_key": "Other(32 bit)",
        "platform": "Other"
      },
      {
        "os_bit": 64,
        "os_type": "Linux",
        "os_version": "Other(64 bit)",
        "os_version_key": "Other(64 bit)",
        "platform": "Other"
      },
      {
        "os_bit": 32,
        "os_type": "Linux",
        "os_version": "Other Linux(32 bit)",
        "os_version_key": "Other Linux(32 bit)",
        "platform": "Other"
      },
      {
        "os_bit": 64,
        "os_type": "Linux",
        "os_version": "Other Linux(64 bit)",
        "os_version_key": "Other Linux(64 bit)",
        "platform": "Other"
      }
    ]
  }
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
