import argparse
import json
import os
import sys


def main() -> int:
    parser = argparse.ArgumentParser()
    parser.add_argument("--base-url", required=True)
    parser.add_argument("--person-image", required=True)
    parser.add_argument("--cloth-image", required=True)
    parser.add_argument("--cloth-type", default="upper")
    parser.add_argument("--num-inference-steps", type=int, default=50)
    args = parser.parse_args()

    try:
        from gradio_client import Client, handle_file
    except Exception as exc:
        print(f"failed to import gradio_client: {exc}", file=sys.stderr)
        return 2

    try:
        if not args.base_url.strip():
            print("predict failed: base_url is empty", file=sys.stderr)
            return 1
        if not args.person_image.strip():
            print("predict failed: person_image is empty", file=sys.stderr)
            return 1
        if not args.cloth_image.strip():
            print("predict failed: cloth_image is empty", file=sys.stderr)
            return 1
        if not os.path.exists(args.person_image):
            print(f"predict failed: person_image path does not exist: {args.person_image!r}", file=sys.stderr)
            return 1
        if not os.path.exists(args.cloth_image):
            print(f"predict failed: cloth_image path does not exist: {args.cloth_image!r}", file=sys.stderr)
            return 1

        # Suppress "Loaded as API: ..." message from gradio_client
        import io
        old_stdout = sys.stdout
        sys.stdout = io.StringIO()
        try:
            client = Client(args.base_url)
        finally:
            sys.stdout = old_stdout

        result = client.predict(
            person_image=handle_file(args.person_image),
            cloth_image=handle_file(args.cloth_image),
            cloth_type=args.cloth_type,
            num_inference_steps=args.num_inference_steps,
            api_name="/submit_function",
        )

        result_image_path = ""
        processing_time = 0.0

        if isinstance(result, (list, tuple)) and len(result) >= 1:
            if isinstance(result[0], str):
                result_image_path = result[0]
            elif isinstance(result[0], dict):
                result_image_path = result[0].get("path") or result[0].get("url") or ""

        if isinstance(result, (list, tuple)) and len(result) >= 2:
            second = result[1]
            if isinstance(second, (int, float)):
                processing_time = float(second)
            elif isinstance(second, dict):
                value = second.get("value")
                if isinstance(value, (int, float)):
                    processing_time = float(value)

        output = {
            "result_image_path": result_image_path,
            "processing_time": processing_time,
            "raw_output": repr(result),
        }
        print(json.dumps(output, ensure_ascii=False))
        return 0
    except Exception as exc:
        print(f"predict failed: {exc}", file=sys.stderr)
        return 1


if __name__ == "__main__":
    raise SystemExit(main())
