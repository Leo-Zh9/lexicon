"""Embedding providers. All return L2-normalized float32 vectors of DIM."""

import hashlib

import numpy as np

DIM = 384


class HashEmbedder:
    """Character-trigram feature hashing. Deterministic and offline, used in
    tests and CI; it is a lexical signal, not a semantic model."""

    name = "hash-trigram-384"

    def embed(self, texts: list[str]) -> np.ndarray:
        out = np.zeros((len(texts), DIM), dtype=np.float32)
        for i, t in enumerate(texts):
            s = f"  {t.lower()} "
            for j in range(len(s) - 2):
                h = int.from_bytes(hashlib.blake2b(s[j:j + 3].encode(), digest_size=4).digest(), "little")
                out[i, h % DIM] += 1.0 if (h >> 31) & 1 else -1.0
            n = np.linalg.norm(out[i])
            if n:
                out[i] /= n
        return out


class FastEmbedEmbedder:
    """Local ONNX sentence-embedding model through fastembed. The model is
    downloaded once into the fastembed cache."""

    def __init__(self, model: str):
        from fastembed import TextEmbedding
        self.name = model
        self.m = TextEmbedding(model_name=model)

    def embed(self, texts: list[str]) -> np.ndarray:
        v = np.array(list(self.m.embed(texts, batch_size=64)), dtype=np.float32)
        if v.shape[1] != DIM:
            raise ValueError(f"{self.name} has {v.shape[1]} dimensions; the index expects {DIM}")
        v /= np.linalg.norm(v, axis=1, keepdims=True)
        return v


def make_embedder(cfg):
    if cfg.embedding_provider == "hash":
        return HashEmbedder()
    return FastEmbedEmbedder(cfg.embedding_model)
