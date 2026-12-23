// A browser's page translation puts an element with the translated text in the place of a text node: Chrome a <font>,
// Yandex a <ya-tr-span>. React keeps the node: moving or removing it throws, which unmounts the page, and a new value
// never shows. So the node goes back in that element's place before React moves or removes it and once React changes its
// text, and the browser translates it again.
const TRANSLATIONS = ['FONT', 'YA-TR-SPAN'];
const translations = new WeakMap<Node, ChildNode>();

const restore = (node: Node | null) => {
	const translation = node && translations.get(node);
	if (!translation) return;
	translations.delete(node);
	translation.replaceWith(node);
};

const textChanges = new MutationObserver(records => records.forEach(({ target }) => restore(target)));

new MutationObserver(records => {
	for (const { addedNodes, removedNodes, previousSibling } of records) {
		const translation = addedNodes[0] ?? previousSibling;
		if (!TRANSLATIONS.includes(translation?.nodeName ?? '')) continue;
		for (const node of removedNodes) {
			// A text React moves away from behind a translation is also removed, and that translation is its neighbour's.
			const moved = node.parentNode && !translation.contains(node);
			if (node.nodeType !== Node.TEXT_NODE || moved) continue;
			translations.set(node, translation as ChildNode);
			textChanges.observe(node, { characterData: true });
		}
	}
}).observe(document, { childList: true, subtree: true });

// Another translator takes nodes out in a way the observer above does not know: Safari joins the texts next to each other
// and leaves no element of its own. Only a translator or an extension takes a text out. An element can be lost through a
// mistake of ours, so that throws as it should, unless a translation is on the page.
const isLost = (node: Node, parent: Node) => node.parentNode !== parent && (node.nodeType === Node.TEXT_NODE || !!document.querySelector(TRANSLATIONS.join()));

const { appendChild, insertBefore, removeChild } = Node.prototype;

Node.prototype.appendChild = function <T extends Node>(this: Node, node: T): T {
	restore(node);
	return appendChild.call(this, node) as T;
};

Node.prototype.insertBefore = function <T extends Node>(this: Node, node: T, before: Node | null): T {
	// A translator that undoes its work puts the text in front of its translation.
	if (translations.get(node) !== before) restore(node);
	restore(before);
	return insertBefore.call(this, node, before && isLost(before, this) ? null : before) as T;
};

Node.prototype.removeChild = function <T extends Node>(this: Node, node: T): T {
	restore(node);
	if (!isLost(node, this)) return removeChild.call(this, node) as T;
	if (node.parentNode) removeChild.call(node.parentNode, node);
	return node;
};
