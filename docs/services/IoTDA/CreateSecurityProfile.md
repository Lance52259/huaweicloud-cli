# CreateSecurityProfile

#### 接口说明
应用服务器调用该接口创建安全态势感知配置。
#### 限制
#### 目前支持的安全配置项有：

| 配置名              | 默认告警级别 |   默认安全级别   | 设备维度 | 平台检测/设备上报 | 配置结构体   | 说明        |
| :------------------ | :----------- | :--------------- | :------- | :---------------- | :----------------- | :-----------|
| DEVICE_MEMORY_CHECK | CRITICAL  | ADVANCE_SECURITY | 是       | 设备上报          | [{"key":"memory_threshold","value":80},{"key":"report_period","value":1}] | 设备内存泄漏检测，report_period：上报周期单位(小时) 取值范围[1, 24]；memory_threshold内存检测阈值百分比，取值范围：[1, 100] |
| DEVICE_PORT_CHECK   | CRITICAL     | ADVANCE_SECURITY | 是       | 设备上报          | [{"key":"safety_ports","value":[80,8080]},{"key":"report_period","value":1}] | 设备异常端口检测，report_period：上报周期单位(小时) 取值范围[1, 24]；safety_ports：安全端口白名单，数组，取值范围:[1, 65535] |
| DEVICE_CPU_USAGE_CHECK | CRITICAL  | ADVANCE_SECURITY | 是       | 设备上报          | [{"key":"cpu_usage_threshold","value":80},{"key":"report_period","value":1}] | 设备CPU使用率检测，report_period：上报周期单位(小时) 取值范围[1, 24]；cpu_usage_threshold：CPU检测阈值百分比，取值范围：[1, 100] |
| DEVICE_DISK_SPACE_CHECK | CRITICAL  | ADVANCE_SECURITY | 是       | 设备上报          | [{"key":"disk_space_threshold","value":80},{"key":"report_period","value":1}] | 设备磁盘使用率检测，report_period：上报周期单位(小时) 取值范围[1, 24]；disk_space_threshold：磁盘检测阈值百分比，取值范围：[1, 100] |
| DEVICE_BATTERY_PERCENTAGE_CHECK | CRITICAL  | ADVANCE_SECURITY | 是       | 设备上报          | [{"key":"battery_percentage_threshold","value":20},{"key":"report_period","value":1}] | 设备电池电量检测，report_period：上报周期单位(小时) 取值范围[1, 24]；battery_percentage_threshold：电池检测阈值百分比，取值范围：[1, 100] |
| DEVICE_LOGIN_LOCAL_CHECK | MINOR  | BASIC_SECURITY | 是       | 设备上报          | NA | 设备本地登录检测 |
| DEVICE_MALICIOUS_IP_CHECK | MINOR  | BASIC_SECURITY | 是       | 设备上报          | {"key":"safety_ips","value":["192.168.0.0/16"]} | 设备恶意ip检测 |
| DEVICE_LOGIN_BRUTE_FORCE_CHECK | MINOR  | BASIC_SECURITY | 是       | 设备上报          | NA | 设备暴力破解登录检测 |
| DEVICE_FILE_TAMPER_CHECK | MINOR  | BASIC_SECURITY | 是       | 设备上报          | NA | 设备本地文件篡改检测 |
| INSECURE_TLS_PROTOCOL_CHECK | MAJOR  | ULTIMATE_SECURITY | 是       | 平台检测          | NA | 设备使用不安全的TLS协议接入检测 |
| INSECURE_CIPHER_SUITE_CHECK | MAJOR  | ULTIMATE_SECURITY | 是       | 平台检测          | NA | 设备使用不安全TLS加密套件接入检测 |
| CONNECT_MULTIPLE_TIMES_CHECK | CRITICAL  | ULTIMATE_SECURITY | 是       | 平台检测          | NA | 设备单位时间内多次建链检测 |
| SECRET_COMPLEXITY_CHECK | MAJOR  | ULTIMATE_SECURITY | 是       | 平台检测          | NA | 设备弱密码检测 |
| TLS_CONNECT_CHECK | MINOR  | ULTIMATE_SECURITY | 是       | 平台检测          | NA | 设备是否使用TLS加密通讯协议检测 |
| DEVICE_AUTH_FAIL_CHECK | CRITICAL  | ULTIMATE_SECURITY | 是       | 平台检测          | NA | 设备鉴权失败检测 |
| DEVICE_OFFLINE_CHECK | CRITICAL  | ULTIMATE_SECURITY | 是       | 平台检测          | NA | 设备异常离线检测 |

- 云服务：IoTDA（IoTDA）
- 接口版本：v5
- 请求方式：`POST /v5/iot/{{project_id}}/security-profiles`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Instance-Id
    optional    string    header    **参数说明**：实例ID。物理多租下各实例的唯一标识，一般华为云租户无需携带该参数，仅在物理多租场景下从管理面访问API时需要携带该参数。您可以在IoTDA管理控制台界面，选择左侧导航栏“总览”页签查看当前实例的ID。
  --Sp-Auth-Token
    optional    string    header    Sp用户Token。通过调用IoBPS服务获取SP用户Token
  --security_type
    required    string    body    安全态势感知配置类型
  --alarm_level
    optional    string    body    安全态势感知告警级别，CRITICAL：严重告警，MAJOR：重要告警，MINOR：一般告警
  --enable
    optional    boolean    body    安全态势感知项是否开启
  --profile.[N].key
    optional    string    body    安全态势感知项配置值名称
  --profile.[N].value
    optional    object    body    安全态势感知项配置值，数据格式参考创建安全态势感知接口说明
  --profile_targets.target_ids.[N]
    optional    array<string>    body    绑定对象id列表，target_type为PRODUCT时，由于产品ID在不同资源空间下可以重复，target_id格式为：资源空间ID:产品ID；资源空间ID与产品ID使用冒号拼接而成。
  --profile_targets.target_type
    optional    string    body    安全态势感知配置绑定的对象，目前仅支持PRODUCT产品级别，仅对设备级别的安全态势感知项生效。
  --security_level
    optional    string    body    安全态势感知项所属安全风险级别；BASIC_SECURITY：基础安全，ADVANCE_SECURITY：高级安全，ULTIMATE_SECURITY：极致安全
```

## 请求示例

1. 执行 `hcloud IoTDA CreateSecurityProfile --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTDA CreateSecurityProfile --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "alarm_level": "value",
    "enable": true,
    "profile": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "profile_targets": {
      "target_ids": [
        {}
      ],
      "target_type": "value"
    },
    "security_level": "value",
    "security_type": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud IoTDA CreateSecurityProfile --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  profile_id
    string    安全态势感知配置id
  security_type
    string    安全态势感知配置类型
  alarm_level
    string    安全态势感知告警级别，CRITICAL：严重告警，MAJOR：重要告警，MINOR：一般告警
  security_level
    string    安全态势感知项所属安全风险级别；BASIC_SECURITY：基础安全，ADVANCE_SECURITY：高级安全，ULTIMATE_SECURITY：极致安全
  enable
    boolean    安全态势感知项是否开启
  profile.[N].key
    string    安全态势感知项配置值名称
  profile.[N].value
    object    安全态势感知项配置值，数据格式参考创建安全态势感知接口说明
  profile_targets.target_type
    string    安全态势感知配置绑定的对象，目前仅支持PRODUCT产品级别，仅对设备级别的安全态势感知项生效。
  profile_targets.target_ids.[N]
    array<string>    绑定对象id列表，target_type为PRODUCT时，由于产品ID在不同资源空间下可以重复，target_id格式为：资源空间ID:产品ID；资源空间ID与产品ID使用冒号拼接而成。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "alarm_level": "CRITICAL",
  "enable": true,
  "profile": [
    {
      "key": "memory_threshold",
      "value": 80
    }
  ],
  "profile_id": "04ed32dc1b0025b52fe3c01a27c2babc",
  "profile_targets": {
    "target_ids": [
      "1d7616926636486cb05120018018cafc:67443bd4ad7db3647deb4f7a"
    ],
    "target_type": "PRODUCT"
  },
  "security_level": "BASIC_SECURITY",
  "security_type": "DEVICE_MEMORY_CHECK"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
