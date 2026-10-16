# RunTts

语音合成，是一种将文本转换成逼真语音的服务。用户通过实时访问和调用API获取语音合成结果，将用户输入的文字合成为音频。通过音色选择、自定义音量、语速，为企业和个人提供个性化的发音服务

- 云服务：SIS（SIS）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/tts`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --text
    required    string    body    待合成的文本，文本长度限制小于500字符。
  --config.audio_format
    optional    string    body    语音格式头：wav、mp3、pcm。
    默认：wav
  --config.pitch
    optional    integer    body    音高。
    取值范围： [-500,500]
    
    默认值：0
  --config.property
    optional    string    body    语音合成特征字符串，组成形式为{language}_{speaker}_{domain}，即“语种_人员标识_领域”。发音人分为普通发音人和精品发音人。
    
    普通发音人每100字计一次调用，取值范围如下： 
    
    chinese_xiaoqi_common  小琪，标准女声发音人。
    
    chinese_xiaoyu_common  小宇，标准男声发音人。
    
    chinese_xiaoyan_common  小燕，温柔女声发音人。
    
    chinese_xiaowang_common  小王，童声发音人。
    
    chinese_xiaowen_common   小雯，柔美女声发音人。
    
    chinese_xiaojing_common 小婧，俏皮女声发音人。
    
    chinese_xiaosong_common  小宋，激昂男声发音人。
    
    chinese_xiaoxia_common   小夏，热情女声发音人。
    
    chinese_xiaodai_common   小呆，呆萌童声发音人。
    
    chinese_xiaoqian_common  小倩，成熟女声发音人。
    
    english_cameal_common    cameal，柔美女声英文发音人。
    
    
    精品发音人每50字计一次调用，区域仅支持cn-north-4，cn-east-3，暂时不支持音高调节，取值范围如下：
    
    chinese_huaxiaoxia_common  华小夏，热情女声发音人。
    
    chinese_huaxiaogang_common  华晓刚，利落男声发音人。
    
    chinese_huaxiaolu_common  华小璐，知性女声发音人。
    
    chinese_huaxiaoshu_common  华小舒，舒缓女声发音人。
    
    chinese_huaxiaowei_common  华小唯，嗲柔女声发音人。
    
    chinese_huaxiaoliang_common  华小靓，嘹亮女声发音人。
    
    chinese_huaxiaodong_common  华晓东，成熟男声发音人。
    
    chinese_huaxiaoyan_common  华小颜，严厉女声发音人。
    
    chinese_huaxiaoxuan_common  华小萱，台湾女声发音人。
    
    chinese_huaxiaowen_common  华小雯，柔美女声发音人。
    
    chinese_huaxiaoyang_common  华晓阳，朝气男声发音人。
    
    chinese_huaxiaomin_common  华小闽，闽南女声发音人。
    
    chinese_huanvxia_literature 华女侠，武侠女生发音人，只支持16k的采样率。
    
    chinese_huaxiaoxuan_literature 华晓悬，悬疑男声发音人，只支持16k的采样率。
    
    chinese_huaxiaomei_common 华小美，温柔女声发音人。
    
    chinese_huaxiaofei_common 华小飞，朝气男声发音人。
    
    chinese_huaxiaolong_common 华小龙，朝气男声发音人。
    
    chinese_huaxiaorui_common 华小蕊，知性女声发音人。
    
    chinese_huaxiaoru_common 华小汝，柔美女声发音人(中英混)。
    
    chinese_huaxiaohan_common 华小涵，知性女声发音人(中英混)。
    
    chinese_huaxiaoning_common 华小宁，沉稳男声发言人(中英混)。
    
    chinese_huaxiaozhen_common 华小珍，温柔女声发音人(中英混)。
    
    chinese_huaxiaoman_common 华小曼，温柔女声发音人(中英混)。
    
    chinese_huaxiaofang_common 华小芳，朝气女声发音人(中英混)。
    
    chinese_huaxiaojun_common 华小筠，成熟女声发音人(中英混)。
    
    english_alvin_common alvin，成熟男声纯英文发音人。
    
    english_amy_common amy amy，成熟女声纯英文发音人。
    
    默认：chinese_xiaoyan_common
  --config.sample_rate
    optional    string    body    采样率：16000、8000
    默认：8000
  --config.speed
    optional    integer    body    语速。
    取值范围：[-500,500]
    
    默认值：0
  --config.volume
    optional    integer    body    音量。
    取值范围：[0, 100]
    
    默认值：50
```

## 请求示例

1. 执行 `hcloud SIS RunTts --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SIS RunTts --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "config": {
      "audio_format": "value",
      "pitch": 1,
      "property": "value",
      "sample_rate": "value",
      "speed": 1,
      "volume": 1
    },
    "text": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud SIS RunTts --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  trace_id
    string    服务内部的令牌，可用于在日志中追溯具体流程。
    
    在某些错误情况下可能没有此令牌字符串。
  result.data
    string    语音数据， Base64编码格式返回。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "data": "/+MgxAAUeHpMAUkQAANhuRAC..."
  },
  "trace_id": "567e8537-a89c-13c3-a882-826321939651"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "SIS.0002",
  "error_msg": "auth failed, please check if token correct."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "SIS.0003",
  "error_msg": "Internal system error, please try again."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
