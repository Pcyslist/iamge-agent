新的服务接口入参中的tools的结构定义如下：
```json
{
    "appPkg": "com.hihonor.camera",
    "channel": "appmcp",
    "description": "常规拍照工具，用于人/猫/狗等拍摄。subjectType: 0\u003d人, 1\u003d猫, 2\u003d狗, -1\u003d其他；targetCount: -1 表示用户未指定数量，后处理将随机赋值(非合影1~9, 合影1~3)，最多30；outputFormat: 0\u003dPHOTO, 1\u003dLIVEPHOTO, 2\u003dVIDEO；shootingInterval: -1 表示用户未指定间隔，后处理将随机赋值(非合影1~5秒, 合影3~5秒)，单位ms；videoDuration 视频时长（秒），-1 表示未指定。workflowType: SEMANTIC_GENERAL\u003d通用, GROUP_PHOTO\u003d合影。",
    "inputSchema": {
        "properties": {
            "workflowType": {
                "type": "string",
                "description": "SEMANTIC_GENERAL\u003d通用 workflow, GROUP_PHOTO\u003d合影 workflow",
                "enum": [
                    "SEMANTIC_GENERAL",
                    "GROUP_PHOTO"
                ]
            },
            "outputFormat": {
                "type": "integer",
                "description": "0\u003dPHOTO, 1\u003dLIVEPHOTO, 2\u003dVIDEO",
                "enum": [
                    0.0,
                    1.0,
                    2.0
                ]
            },
            "subjectType": {
                "type": "integer",
                "description": "拍摄主体类别：0\u003d人物, 1\u003d猫, 2\u003d狗, -1\u003d其他",
                "enum": [
                    -1.0,
                    0.0,
                    1.0,
                    2.0
                ]
            },
            "targetCount": {
                "type": "integer",
                "description": "拍摄数量，-1 表示未指定"
            },
            "shootingInterval": {
                "type": "integer",
                "description": "拍摄间隔(ms)，-1 表示未指定"
            },
            "videoDuration": {
                "type": "integer",
                "description": "视频时长（秒），-1 表示未指定"
            }
        },
        "required": [
            "workflowType",
            "outputFormat",
            "subjectType",
            "targetCount",
            "shootingInterval"
        ],
        "type": "object"
    },
    "name": "captureTaskByAImage",
    "underageControl": false
}
```

preprocess接口输入参数中的tools的定义如下：
```json
{
    "type": "function",
    "function": {
        "name": "captureTaskByAImage",
        "description": "拍照工具，用于拍摄照片或视频。每个task只支持一种outputFormat，若用户需要多种格式需拆分为多个task。",
        "parameters": {
            "type": "object",
            "properties": {
                "subjectType": {
                    "type": "integer",
                    "enum": [-1, 0, 1, 2],
                    "description": "拍摄主体类别：0=人物，1=猫，2=狗，-1=其他。必填，用户说什么就填什么。"
                },
                "targetCount": {
                    "type": "integer",
                    "description": "拍摄数量(张数或段数)。必填，用户未指定时填-1。"
                },
                "outputFormat": {
                    "type": "integer",
                    "enum": [-1, 0, 1, 2],
                    "description": "内容格式：0=PHOTO(照片), 1=LIVE_PHOTO(实况照片), 2=VIDEO(视频)。必填，-1表示未指定，后处理随机赋值。"
                },
                "shootingInterval": {
                    "type": "integer",
                    "description": "拍摄间隔(秒)。必填，用户未指定时填-1。"
                },
                "workflowType": {
                    "type": "string",
                    "enum": ["SEMANTIC_GENERAL", "GROUP_PHOTO", "PARTY_RECORD"],
                    "description": "工作流类型。必填。SEMANTIC_GENERAL=通用场景；GROUP_PHOTO=合影场景；PARTY_RECORD=聚会场景。"
                },
                "videoDuration": {
                    "type": "integer",
                    "description": "视频单段时长（秒）。仅VIDEO格式时有效。必填，用户未指定时填-1。"
                }
            },
            "required": ["subjectType", "targetCount", "outputFormat", "shootingInterval", "workflowType", "videoDuration"]
        }
    }
}
```

根据以上的结构变动，来重构目前的代码